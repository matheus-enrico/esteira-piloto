package rotas_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"app/internal/dados/bancoteste"
)

type resposta struct {
	ID     string `json:"id"`
	Sala   string `json:"sala"`
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
	Pessoa string `json:"pessoa"`
	Erro   string `json:"erro"`
}

func reservarComo(t *testing.T, app http.Handler, pessoa, sala, inicio, fim string) (int, resposta) {
	t.Helper()
	corpo := `{"sala":"` + sala + `","inicio":"` + inicio + `","fim":"` + fim + `"}`
	codigo, texto := pedir(t, app, http.MethodPost, "/reservas", corpo, map[string]string{"X-Pessoa": pessoa})
	var r resposta
	if err := json.Unmarshal([]byte(texto), &r); err != nil {
		t.Fatalf("resposta não é JSON: %d %s", codigo, texto)
	}
	return codigo, r
}

var formatoUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func TestReservaDevolveOsHorariosComODeslocamentoDeNovaYork(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct{ nome, inicio, fim, inicioVolta, fimVolta string }{
		{"antes do horário de verão", "2027-03-10T09:00", "2027-03-10T10:30", "2027-03-10T09:00:00-05:00", "2027-03-10T10:30:00-05:00"},
		{"depois de 14/03/2027", "2027-03-15T09:00", "2027-03-15T10:30", "2027-03-15T09:00:00-04:00", "2027-03-15T10:30:00-04:00"},
		{"no dia da mudança do horário de verão", "2027-03-14T09:00", "2027-03-14T10:30", "2027-03-14T09:00:00-04:00", "2027-03-14T10:30:00-04:00"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, r := reservarComo(t, app, "ana", "azul", c.inicio, c.fim)

			if codigo != http.StatusCreated {
				t.Fatalf("veio %d %+v", codigo, r)
			}
			if !formatoUUID.MatchString(r.ID) || r.Sala != "azul" || r.Pessoa != "ana" ||
				r.Inicio != c.inicioVolta || r.Fim != c.fimVolta {
				t.Fatalf("veio %+v", r)
			}
		})
	}
}

func TestRecusaPessoaAusenteOuForaDoFormatoCom401(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := map[string]map[string]string{
		"sem cabeçalho": {},
		"vazio":         {"X-Pessoa": ""},
		"maiúscula":     {"X-Pessoa": "Ana"},
		"espaço":        {"X-Pessoa": "ana maria"},
		"sublinhado":    {"X-Pessoa": "ana_maria"},
		"acento":        {"X-Pessoa": "joão"},
		"41 caracteres": {"X-Pessoa": strings.Repeat("a", 41)},
		"quebra linha":  {"X-Pessoa": "ana\n"},
		"byte nulo":     {"X-Pessoa": "ana\x00"},
		"byte inválido": {"X-Pessoa": "ana\xff"},
	}
	corpo := `{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`
	for nome, cabecalhos := range casos {
		t.Run(nome, func(t *testing.T) {
			codigo, texto := pedir(t, app, http.MethodPost, "/reservas", corpo, cabecalhos)

			var r resposta
			if codigo != http.StatusUnauthorized || json.Unmarshal([]byte(texto), &r) != nil || r.Erro == "" {
				t.Fatalf("veio %d %s", codigo, texto)
			}
		})
	}
}

func TestAceitaPessoaCom40Caracteres(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)

	codigo, r := reservarComo(t, app, "a-"+strings.Repeat("9", 38), "azul", "2027-03-10T09:00", "2027-03-10T10:00")

	if codigo != http.StatusCreated {
		t.Fatalf("veio %d %+v", codigo, r)
	}
	if codigo, r := reservarComo(t, app, "0", "amarela", "2027-03-10T09:00", "2027-03-10T10:00"); codigo != http.StatusCreated {
		t.Fatalf("pessoa com 1 caractere na sala amarela: %d %+v", codigo, r)
	}
}

func TestRecusaHorarioForaDasRegrasDizendoQualFalhou(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct{ nome, inicio, fim, mensagem string }{
		{"fora da grade", "2027-03-10T09:10", "2027-03-10T10:00", "múltiplos de 15 minutos"},
		{"fim fora da grade", "2027-03-10T09:00", "2027-03-10T10:05", "múltiplos de 15 minutos"},
		{"antes das 07:00", "2027-03-10T06:45", "2027-03-10T07:30", "entre 07:00 e 22:00"},
		{"depois das 22:00", "2027-03-10T21:30", "2027-03-10T22:15", "entre 07:00 e 22:00"},
		{"dias diferentes", "2027-03-10T21:00", "2027-03-11T08:00", "mesmo dia"},
		{"meses diferentes", "2027-03-31T21:00", "2027-04-01T08:00", "mesmo dia"},
		{"anos diferentes", "2027-12-31T21:00", "2028-01-01T08:00", "mesmo dia"},
		{"menos de 15 min", "2027-03-10T09:00", "2027-03-10T09:00", "pelo menos 15 minutos"},
		{"fim antes do início", "2027-03-10T10:00", "2027-03-10T09:00", "pelo menos 15 minutos"},
		{"mais de 4 h", "2027-03-10T09:00", "2027-03-10T13:15", "no máximo 4 horas"},
		{"a mais de 90 dias", "2027-05-31T09:00", "2027-05-31T10:00", "até 90 dias"},
		{"primeiro horário do 91º dia", "2027-05-31T07:00", "2027-05-31T07:15", "até 90 dias"},
		{"no passado", "2027-02-26T09:00", "2027-02-26T10:00", "passado"},
		{"mais cedo no mesmo dia", "2027-03-01T07:45", "2027-03-01T08:15", "passado"},
		{"já começou hoje", "2027-03-01T08:00", "2027-03-01T09:00", "passado"},
		{"início vazio", "", "2027-03-10T10:00", `falta o campo "inicio"`},
		{"início sem formato", "amanhã", "2027-03-10T10:00", "inicio deve estar no formato"},
		{"fim vazio", "2027-03-10T09:00", "", `falta o campo "fim"`},
		{"fim com segundos", "2027-03-10T09:00", "2027-03-10T10:00:00", "fim deve estar no formato"},
		{"data inexistente", "2027-02-30T09:00", "2027-02-30T10:00", "inicio deve estar no formato"},
	}
	vistas := map[string]string{}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, r := reservarComo(t, app, "ana", "azul", c.inicio, c.fim)

			if codigo != http.StatusUnprocessableEntity || !strings.Contains(r.Erro, c.mensagem) {
				t.Fatalf("veio %d %q, esperava 422 com %q", codigo, r.Erro, c.mensagem)
			}
			if outra, ok := vistas[r.Erro]; ok && !strings.Contains(outra, c.mensagem) {
				t.Fatalf("a mesma mensagem %q para regras diferentes", r.Erro)
			}
			vistas[r.Erro] = c.mensagem
		})
	}
}

func TestAceitaOsLimitesDasRegrasDeHorario(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct{ nome, inicio, fim string }{
		{"de 07:00, com 15 min", "2027-03-10T07:00", "2027-03-10T07:15"},
		{"até 22:00, com 4 h", "2027-03-11T18:00", "2027-03-11T22:00"},
		{"no dia da mudança do horário de verão, de 07:00", "2027-03-14T07:00", "2027-03-14T07:15"},
		{"no dia da mudança do horário de verão, até 22:00", "2027-03-14T18:00", "2027-03-14T22:00"},
		{"no 90º dia", "2027-05-30T09:00", "2027-05-30T10:00"},
		{"último horário do 90º dia", "2027-05-30T21:45", "2027-05-30T22:00"},
	}
	for i, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, r := reservarComo(t, app, fmt.Sprintf("pessoa-%d", i), "verde", c.inicio, c.fim)

			if codigo != http.StatusCreated {
				t.Fatalf("veio %d %+v", codigo, r)
			}
		})
	}
}

func TestRecusaSalaQueNaoExisteCom404(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for _, sala := range []string{"roxa", "AZUL", "azul\\u0000", "sala-1", strings.Repeat("a", 20), strings.Repeat("a", 21)} {
		t.Run(sala, func(t *testing.T) {
			codigo, r := reservarComo(t, app, "ana", sala, "2027-03-10T09:00", "2027-03-10T10:00")

			if codigo != http.StatusNotFound || r.Erro == "" {
				t.Fatalf("veio %d %+v", codigo, r)
			}
		})
	}
}
