package rotas_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"app/internal/dados/bancoteste"
)

// marca vai dentro de todo texto sorteado e não existe em nenhuma mensagem: se aparece no erro ou no log, vazou.
const marca = "zqxj"

// campoDeTexto é um lugar por onde chega texto de fora. Com o texto errado, a resposta é sempre codigo.
type campoDeTexto struct {
	nome   string
	codigo int
	maximo int    // 0 se o tamanho não tem limite próprio
	aceito int    // a resposta certa ao texto no tamanho máximo
	certo  string // um texto certo, para estragar; vazio se servem letras
	pedido func(texto string) pedidoCru
}

type pedidoCru struct {
	metodo, caminho, corpo string
	cabecalhos             map[string]string
}

var estragos = []string{"\xff", "\xc3", "\xed\xa0\x80", "\x00", "\x01", "\x1f", "\x7f", "\n", "\r\n", "\t"}
var estragosForaDaChave = append([]string{" ", "'", `"`, `\`, ";", "%", "$1", "é", "A", "_", "\u2028", "' OR '1'='1", "'; DROP TABLE reservas; --"}, estragos...)

func TestTextoSorteadoNuncaDa500NemChegaAoBancoForaDoFormato(t *testing.T) {
	log := gravarLog(t)
	aberto := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	banco := bancoteste.Novo(t)
	_ = banco.Close()
	fechado := aplicacao(t, banco, agoraPadrao)
	campos := camposDeTexto(t)
	for range 1500 {
		campo := umDe(t, campos...)
		texto := estragar(t, campo)
		caso := fmt.Sprintf("%s = %q", campo.nome, texto)
		p := campo.pedido(texto)

		// Com o banco fechado, chegar a ele daria 503.
		for nome, app := range map[string]http.Handler{"no ar": aberto, "fechado": fechado} {
			veio := chamar(t, app, p.metodo, p.caminho, p.corpo, p.cabecalhos)
			if veio.Code != campo.codigo {
				t.Fatalf("%s, banco %s: veio %d %s, esperava %d\n%+q", caso, nome, veio.Code, corpoDe(veio), campo.codigo, p)
			}
			conferirSemTexto(t, caso, veio, log.String())
		}
	}
	for range 300 {
		campo := umDe(t, campos...)
		if campo.maximo == 0 {
			continue
		}
		texto := completar(t, campo, campo.maximo)
		caso := fmt.Sprintf("%s = %q, no limite", campo.nome, texto)
		p := campo.pedido(texto)

		veio := chamar(t, aberto, p.metodo, p.caminho, p.corpo, p.cabecalhos)

		if veio.Code != campo.aceito {
			t.Fatalf("%s: veio %d %s, esperava %d\n%+q", caso, veio.Code, corpoDe(veio), campo.aceito, p)
		}
		conferirSemTexto(t, caso, veio, log.String())
	}
}

// conferirSemTexto confere que o erro está em JSON e que nem ele nem o log trazem o texto de quem pediu ou SQL.
func conferirSemTexto(t *testing.T, caso string, veio *httptest.ResponseRecorder, log string) {
	t.Helper()
	corpo := corpoDe(veio)
	var r respostaErroJSON
	if veio.Code >= 400 && (json.Unmarshal([]byte(corpo), &r) != nil || r.Erro == "" || strings.Contains(corpo, marca)) {
		t.Fatalf("%s: veio %d %s", caso, veio.Code, corpo)
	}
	if strings.Contains(log, marca) || strings.Contains(log, "SELECT") || strings.Contains(log, "INSERT") {
		t.Fatalf("%s: o log traz o texto ou SQL: %s", caso, log)
	}
}

func camposDeTexto(t *testing.T) []campoDeTexto {
	const naoHa, naoFormato, semNome = http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusUnauthorized
	separados := trechosSeparados{}
	livres := func(pessoa, sala, dia string) pedidoCru {
		return pedidoCru{http.MethodGet, "/salas/" + url.PathEscape(sala) + "/livres?dia=" + url.QueryEscape(dia), "", map[string]string{"X-Pessoa": pessoa}}
	}
	reservar := func(pessoa string, chave *string, troca func(*trecho)) pedidoCru {
		pedido := separados.sortear(t)
		troca(&pedido)
		cabecalhos := map[string]string{"X-Pessoa": pessoa}
		if chave != nil {
			cabecalhos["Chave-Pedido"] = *chave
		}
		corpo := `{"sala":` + aspas(pedido.Sala) + `,"inicio":` + aspas(pedido.Inicio) + `,"fim":` + aspas(pedido.Fim) + `}`
		return pedidoCru{http.MethodPost, "/reservas", corpo, cabecalhos}
	}
	igual := func(*trecho) {}
	return []campoDeTexto{
		// A sala no limite tem o formato certo e não existe.
		{"sala em livres", naoHa, 20, naoHa, "", func(s string) pedidoCru { return livres("ana", s, "2027-03-10") }},
		{"sala ao reservar", naoHa, 20, naoHa, "", func(s string) pedidoCru { return reservar("ana", nil, func(p *trecho) { p.Sala = s }) }},
		{"dia em livres", naoFormato, 0, 0, "2027-03-10", func(s string) pedidoCru { return livres("ana", "azul", s) }},
		{"inicio", naoFormato, 0, 0, "2027-03-10T09:00", func(s string) pedidoCru { return reservar("ana", nil, func(p *trecho) { p.Inicio = s }) }},
		{"fim", naoFormato, 0, 0, "2027-03-10T09:00", func(s string) pedidoCru { return reservar("ana", nil, func(p *trecho) { p.Fim = s }) }},
		{"id", naoHa, 0, 0, idQueNaoExiste, func(s string) pedidoCru {
			return pedidoCru{http.MethodDelete, "/reservas/" + url.PathEscape(s), "", map[string]string{"X-Pessoa": "ana"}}
		}},
		{"X-Pessoa em livres", semNome, 40, http.StatusOK, "", func(s string) pedidoCru { return livres(s, "azul", "2027-03-10") }},
		{"X-Pessoa ao reservar", semNome, 40, http.StatusCreated, "", func(s string) pedidoCru { return reservar(s, nil, igual) }},
		{"X-Pessoa ao listar", semNome, 40, http.StatusOK, "", func(s string) pedidoCru {
			return pedidoCru{http.MethodGet, "/reservas", "", map[string]string{"X-Pessoa": s}}
		}},
		{"X-Pessoa ao cancelar", semNome, 40, naoHa, "", func(s string) pedidoCru {
			return pedidoCru{http.MethodDelete, "/reservas/nao-e-uuid", "", map[string]string{"X-Pessoa": s}}
		}},
		{"Chave-Pedido", naoFormato, 64, http.StatusCreated, "", func(s string) pedidoCru { return reservar("p-"+letras(t, 20), &s, igual) }},
	}
}

// estragar devolve um texto fora do formato do campo: com um caractere proibido em qualquer lugar ou, se há
// limite, comprido demais.
func estragar(t *testing.T, campo campoDeTexto) string {
	t.Helper()
	if campo.maximo > 0 && sortear(t, 4) == 0 {
		return completar(t, campo, campo.maximo+umDe(t, 1, 1, 2, 50))
	}
	ruins := estragosForaDaChave
	if campo.nome == "Chave-Pedido" { // a chave aceita aspas, espaço e acento
		ruins = estragos
	}
	certo := campo.certo
	if certo == "" {
		certo = letras(t, sortear(t, 8))
	}
	onde := entre(t, 0, len(certo))
	ruim := umDe(t, ruins...)
	return certo[:onde] + umDe(t, marca+ruim, ruim+marca) + certo[onde:]
}

// completar devolve um texto só com caracteres que o campo aceita, com o tamanho dado em caracteres. Na
// chave entram SQL, aspas e letras de mais de um byte: o limite dela conta caracteres.
func completar(t *testing.T, campo campoDeTexto, tamanho int) string {
	t.Helper()
	texto := marca
	if campo.nome == "Chave-Pedido" {
		texto += umDe(t, "", "'; DROP TABLE reservas; --", `" \ $1 %s`, "' OR '1'='1", strings.Repeat("é", 30), strings.Repeat("🏢", 30))
	}
	return texto + letras(t, tamanho-len([]rune(texto)))
}

// aspas escreve o texto em JSON sem trocar os bytes inválidos, como faria json.Marshal.
func aspas(texto string) string {
	var saida strings.Builder
	saida.WriteByte('"')
	for _, b := range []byte(texto) {
		switch {
		case b == '"' || b == '\\':
			saida.Write([]byte{'\\', b})
		case b < 0x20:
			fmt.Fprintf(&saida, `\u%04x`, b)
		default:
			saida.WriteByte(b)
		}
	}
	saida.WriteByte('"')
	return saida.String()
}
