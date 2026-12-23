package rotas_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"app/internal/dados/bancoteste"
)

func livresComo(t *testing.T, app http.Handler, pessoa, caminho string) (int, string) {
	t.Helper()
	return pedir(t, app, http.MethodGet, caminho, "", map[string]string{"X-Pessoa": pessoa})
}

func TestDiaSemReservaTemUmIntervaloSoDas7As22ComOFusoDeNovaYork(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct{ nome, dia, esperado string }{
		{"inverno", "2027-03-10", `[{"inicio":"2027-03-10T07:00:00-05:00","fim":"2027-03-10T22:00:00-05:00"}]`},
		{"verão", "2027-07-15", `[{"inicio":"2027-07-15T07:00:00-04:00","fim":"2027-07-15T22:00:00-04:00"}]`},
		{"dia da mudança de hora", "2027-03-14", `[{"inicio":"2027-03-14T07:00:00-04:00","fim":"2027-03-14T22:00:00-04:00"}]`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, corpo := livresComo(t, app, "ana", "/salas/azul/livres?dia="+c.dia)
			if codigo != http.StatusOK || corpo != c.esperado {
				t.Fatalf("veio %d %s", codigo, corpo)
			}
		})
	}
}

func TestComReservasDevolveOsLivresEmOrdemSemIntervaloVazioEntreReservasEncostadas(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for _, p := range []struct{ pessoa, inicio, fim string }{
		{"ana", "2027-03-10T13:00", "2027-03-10T14:00"},
		{"bia", "2027-03-10T09:00", "2027-03-10T10:00"},
		{"caio", "2027-03-10T10:00", "2027-03-10T11:30"}, // encostada na da bia
		{"duda", "2027-03-10T21:00", "2027-03-10T22:00"}, // vai até o fim do dia
		{"eva", "2027-03-11T09:00", "2027-03-11T10:00"},  // outro dia
	} {
		if codigo, r := reservarComo(t, app, p.pessoa, "azul", p.inicio, p.fim); codigo != http.StatusCreated {
			t.Fatalf("%+v: %d %+v", p, codigo, r)
		}
	}
	if codigo, r := reservarComo(t, app, "ana", "verde", "2027-03-10T15:00", "2027-03-10T16:00"); codigo != http.StatusCreated {
		t.Fatalf("outra sala: %d %+v", codigo, r)
	}

	codigo, corpo := livresComo(t, app, "fabi", "/salas/azul/livres?dia=2027-03-10")

	esperado := `[{"inicio":"2027-03-10T07:00:00-05:00","fim":"2027-03-10T09:00:00-05:00"},` +
		`{"inicio":"2027-03-10T11:30:00-05:00","fim":"2027-03-10T13:00:00-05:00"},` +
		`{"inicio":"2027-03-10T14:00:00-05:00","fim":"2027-03-10T21:00:00-05:00"}]`
	if codigo != http.StatusOK || corpo != esperado {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

func TestDepoisDeCancelarOHorarioVoltaAAparecerLivre(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	diaTodo := `[{"inicio":"2027-03-10T07:00:00-05:00","fim":"2027-03-10T22:00:00-05:00"}]`
	codigo, r := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00")
	if codigo != http.StatusCreated {
		t.Fatalf("reservar: %d %+v", codigo, r)
	}
	if _, corpo := livresComo(t, app, "bia", "/salas/azul/livres?dia=2027-03-10"); corpo == diaTodo {
		t.Fatalf("a reserva não sumiu dos livres: %s", corpo)
	}

	if codigo, corpo := cancelarComo(t, app, "ana", r.ID); codigo != http.StatusNoContent {
		t.Fatalf("cancelar: %d %s", codigo, corpo)
	}

	if codigo, corpo := livresComo(t, app, "bia", "/salas/azul/livres?dia=2027-03-10"); codigo != http.StatusOK || corpo != diaTodo {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

func TestSalaQueNaoExisteDa404EDiaForaDoFormatoDa422SemNenhum500(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	salaNaoEncontrada := `{"erro":"sala não encontrada"}`
	diaInvalido := `{"erro":"dia deve estar no formato AAAA-MM-DD"}`
	casos := []struct {
		caminho string
		codigo  int
		corpo   string
	}{
		// rosa tem o formato certo e não existe: precisa consultar a tabela salas, mesmo com o dia vazio.
		{"/salas/rosa/livres?dia=2027-03-10", http.StatusNotFound, salaNaoEncontrada},
		{"/salas/AZUL/livres?dia=2027-03-10", http.StatusNotFound, salaNaoEncontrada},
		{"/salas/%ff/livres?dia=2027-03-10", http.StatusNotFound, salaNaoEncontrada},
		{"/salas/%00/livres?dia=2027-03-10", http.StatusNotFound, salaNaoEncontrada},
		{"/salas/azul%20/livres?dia=2027-03-10", http.StatusNotFound, salaNaoEncontrada},
		{"/salas/aaaaaaaaaaaaaaaaaaaaa/livres?dia=2027-03-10", http.StatusNotFound, salaNaoEncontrada},
		{"/salas/azul/livres?dia=%ff", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/azul/livres?dia=%00", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/azul/livres", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/azul/livres?dia=10/03/2027", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/azul/livres?dia=2027-3-10", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/azul/livres?dia=2027-02-30", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/azul/livres?dia=2027-03-10T09:00", http.StatusUnprocessableEntity, diaInvalido},
	}
	for _, c := range casos {
		t.Run(c.caminho, func(t *testing.T) {
			codigo, corpo := livresComo(t, app, "ana", c.caminho)
			if codigo != c.codigo || corpo != c.corpo {
				t.Fatalf("veio %d %s", codigo, corpo)
			}
		})
	}
}

func TestLivresSemXPessoaValidoDa401(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for _, pessoa := range []string{"", "Ana", "ana\xff"} {
		codigo, _ := livresComo(t, app, pessoa, "/salas/azul/livres?dia=2027-03-10")
		if codigo != http.StatusUnauthorized {
			t.Fatalf("pessoa %q: veio %d", pessoa, codigo)
		}
	}
}

func TestARespostaDosLivresSoTrazIntervalosSemPessoaNemQuemReservou(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	if codigo, r := reservarComo(t, app, "ana-secreta", "azul", "2027-03-10T09:00", "2027-03-10T10:00"); codigo != http.StatusCreated {
		t.Fatalf("reservar: %d %+v", codigo, r)
	}

	codigo, corpo := livresComo(t, app, "bia", "/salas/azul/livres?dia=2027-03-10")

	var lista []map[string]any
	if err := json.Unmarshal([]byte(corpo), &lista); err != nil || codigo != http.StatusOK || len(lista) != 2 {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
	for _, item := range lista {
		if len(item) != 2 || item["inicio"] == nil || item["fim"] == nil {
			t.Fatalf("item com chaves além de inicio e fim: %v", item)
		}
	}
	if strings.Contains(corpo, "ana-secreta") {
		t.Fatalf("a resposta revela quem reservou: %s", corpo)
	}
}
