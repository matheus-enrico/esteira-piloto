package rotas_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"app/internal/dados/bancoteste"
)

func TestRotaQueNaoExisteDa404EmJSON(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct{ metodo, caminho string }{
		{http.MethodGet, "/nada"},
		{http.MethodHead, "/nada"},
		{http.MethodGet, "/reservas/a/b"},
		{http.MethodGet, "/reservas/"},
		{http.MethodGet, "/salas/azul"},
		{http.MethodGet, "/salas/azul/livres/"},
		{http.MethodGet, "/%ff"},
	}
	for _, c := range casos {
		t.Run(c.metodo+" "+c.caminho, func(t *testing.T) {
			resposta := chamar(t, app, c.metodo, c.caminho, "", nil)

			if resposta.Code != http.StatusNotFound || corpoDe(resposta) != `{"erro":"rota não encontrada"}` ||
				resposta.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("veio %d %q %s", resposta.Code, resposta.Header().Get("Content-Type"), corpoDe(resposta))
			}
		})
	}
}

func TestMetodoQueNaoExisteDa405EmJSONComAllow(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct{ metodo, caminho, allow string }{
		{http.MethodPut, "/reservas", "GET, HEAD, POST"},
		{http.MethodPatch, "/reservas", "GET, HEAD, POST"},
		{http.MethodDelete, "/reservas", "GET, HEAD, POST"},
		{http.MethodOptions, "/reservas", "GET, HEAD, POST"},
		{http.MethodPost, "/saude", "GET, HEAD"},
		{http.MethodGet, "/reservas/2c1b3f2e-0000-4000-8000-000000000000", "DELETE"},
		{http.MethodPost, "/reservas/2c1b3f2e-0000-4000-8000-000000000000", "DELETE"},
		{http.MethodDelete, "/salas/azul/livres", "GET, HEAD"},
		{http.MethodPut, "/salas/azul/livres", "GET, HEAD"},
	}
	for _, c := range casos {
		t.Run(c.metodo+" "+c.caminho, func(t *testing.T) {
			resposta := chamar(t, app, c.metodo, c.caminho, "", map[string]string{"X-Pessoa": "ana"})

			if resposta.Code != http.StatusMethodNotAllowed || resposta.Header().Get("Allow") != c.allow ||
				corpoDe(resposta) != `{"erro":"método não permitido nesta rota: use `+c.allow+`"}` ||
				resposta.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("veio %d Allow=%q %s", resposta.Code, resposta.Header().Get("Allow"), corpoDe(resposta))
			}
		})
	}
}

func TestCorpoAcimaDe4KBEmGETEDELETEDa413EmJSON(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	noLimite := strings.Repeat(" ", 4096)
	acimaPorUm := strings.Repeat(" ", 4097)
	grande := `{}` + strings.Repeat(" ", 5000)
	pessoa := map[string]string{"X-Pessoa": "ana"}
	rotasSemCorpo := []struct{ metodo, caminho string }{
		{http.MethodGet, "/reservas"},
		{http.MethodDelete, "/reservas/2c1b3f2e-0000-4000-8000-000000000000"},
		{http.MethodGet, "/salas/azul/livres?dia=2027-03-10"},
		{http.MethodGet, "/saude"},
	}
	for _, c := range rotasSemCorpo {
		for nome, corpo := range map[string]string{"5 KB": grande, "4097 bytes": acimaPorUm} {
			t.Run(nome+" em "+c.metodo+" "+c.caminho, func(t *testing.T) {
				resposta := chamar(t, app, c.metodo, c.caminho, corpo, pessoa)

				if resposta.Code != http.StatusRequestEntityTooLarge ||
					resposta.Header().Get("Content-Type") != "application/json" ||
					corpoDe(resposta) != `{"erro":"corpo maior que 4 KB"}` {
					t.Fatalf("veio %d %q %s", resposta.Code, resposta.Header().Get("Content-Type"), corpoDe(resposta))
				}
			})
		}
	}
	for _, c := range rotasSemCorpo[:3] {
		t.Run("sem X-Pessoa dá 401 antes de olhar o corpo em "+c.metodo+" "+c.caminho, func(t *testing.T) {
			resposta := chamar(t, app, c.metodo, c.caminho, grande, nil)

			if resposta.Code != http.StatusUnauthorized ||
				resposta.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("veio %d %q %s", resposta.Code, resposta.Header().Get("Content-Type"), corpoDe(resposta))
			}
		})
	}
	t.Run("até 4 KB o corpo é ignorado", func(t *testing.T) {
		resposta := chamar(t, app, http.MethodGet, "/reservas", noLimite, pessoa)

		if resposta.Code != http.StatusOK {
			t.Fatalf("veio %d %s", resposta.Code, corpoDe(resposta))
		}
	})
}

func TestCorpoJSONInvalidoOuTipoErradoDa422EmJSON(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	pessoa := map[string]string{"X-Pessoa": "ana"}
	corpos := map[string]string{
		"array":           `[]`,
		"texto":           `"azul"`,
		"número":          `123`,
		"booleano":        `true`,
		"JSON truncado":   `{"sala":"azul"`,
		"sala booleana":   `{"sala":true,"inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`,
		"sala array":      `{"sala":["azul"],"inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`,
		"inicio numérico": `{"sala":"azul","inicio":123,"fim":"2027-03-10T10:00"}`,
		"fim objeto":      `{"sala":"azul","inicio":"2027-03-10T09:00","fim":{}}`,
		"fim booleano":    `{"sala":"azul","inicio":"2027-03-10T09:00","fim":false}`,
	}
	for nome, corpo := range corpos {
		t.Run(nome, func(t *testing.T) {
			resposta := chamar(t, app, http.MethodPost, "/reservas", corpo, pessoa)

			var r respostaErroJSON
			if resposta.Code != http.StatusUnprocessableEntity ||
				resposta.Header().Get("Content-Type") != "application/json" ||
				json.Unmarshal(resposta.Body.Bytes(), &r) != nil || r.Erro == "" {
				t.Fatalf("veio %d %q %s", resposta.Code, resposta.Header().Get("Content-Type"), corpoDe(resposta))
			}
		})
	}
}

func TestErroDeLeituraDoCorpoDa400EmJSON(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for _, c := range []struct{ metodo, caminho string }{
		{http.MethodGet, "/reservas"},
		{http.MethodPost, "/reservas"},
	} {
		t.Run(c.metodo+" "+c.caminho, func(t *testing.T) {
			pedido := httptest.NewRequestWithContext(t.Context(), c.metodo, c.caminho, iotest.ErrReader(errors.New("falha de rede")))
			pedido.Header.Set("X-Pessoa", "ana")
			resposta := httptest.NewRecorder()

			app.ServeHTTP(resposta, pedido)

			if resposta.Code != http.StatusBadRequest ||
				resposta.Header().Get("Content-Type") != "application/json" ||
				corpoDe(resposta) != `{"erro":"corpo não pôde ser lido"}` {
				t.Fatalf("veio %d %q %s", resposta.Code, resposta.Header().Get("Content-Type"), corpoDe(resposta))
			}
		})
	}
}

func TestTextoInvalidoEmQualquerRotaNuncaDa500(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	pedido := `{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`
	uuid := "2c1b3f2e-0000-4000-8000-000000000000"
	ruins := map[string]string{"UTF-8 inválido": "%ff", "NUL": "%00", "controle": "%01", "DEL": "%7f"}
	crus := map[string]string{"UTF-8 inválido": "\xff", "NUL": "\x00", "controle": "\x01", "DEL": "\x7f"}
	jsonEsc := map[string]string{"UTF-8 inválido": `\ufffd`, "NUL": `\u0000`, "controle": `\u0001`, "DEL": `\u007f`}
	for nome, ruim := range ruins {
		cru := crus[nome]
		esc := jsonEsc[nome]
		casos := []struct {
			rota, metodo, caminho, corpo string
			cabecalhos                   map[string]string
		}{
			{"sala em livres", http.MethodGet, "/salas/" + ruim + "/livres?dia=2027-03-10", "", map[string]string{"X-Pessoa": "ana"}},
			{"sala com sufixo inválido em livres", http.MethodGet, "/salas/azul" + ruim + "/livres?dia=2027-03-10", "", map[string]string{"X-Pessoa": "ana"}},
			{"dia em livres", http.MethodGet, "/salas/azul/livres?dia=" + ruim, "", map[string]string{"X-Pessoa": "ana"}},
			{"dia com sufixo inválido em livres", http.MethodGet, "/salas/azul/livres?dia=2027-03-10" + ruim, "", map[string]string{"X-Pessoa": "ana"}},
			{"id ao cancelar", http.MethodDelete, "/reservas/" + ruim, "", map[string]string{"X-Pessoa": "ana"}},
			{"id com sufixo inválido ao cancelar", http.MethodDelete, "/reservas/" + uuid + ruim, "", map[string]string{"X-Pessoa": "ana"}},
			{"sala ao reservar", http.MethodPost, "/reservas", `{"sala":"az` + cru + `ul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`, map[string]string{"X-Pessoa": "ana"}},
			{"sala com escape JSON ao reservar", http.MethodPost, "/reservas", `{"sala":"azul` + esc + `","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`, map[string]string{"X-Pessoa": "ana"}},
			{"inicio com escape JSON ao reservar", http.MethodPost, "/reservas", `{"sala":"azul","inicio":"2027-03-10T09:00` + esc + `","fim":"2027-03-10T10:00"}`, map[string]string{"X-Pessoa": "ana"}},
			{"fim com escape JSON ao reservar", http.MethodPost, "/reservas", `{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00` + esc + `"}`, map[string]string{"X-Pessoa": "ana"}},
			{"X-Pessoa ao reservar", http.MethodPost, "/reservas", pedido, map[string]string{"X-Pessoa": "an" + cru + "a"}},
			{"X-Pessoa ao listar", http.MethodGet, "/reservas", "", map[string]string{"X-Pessoa": "an" + cru + "a"}},
			{"X-Pessoa ao cancelar", http.MethodDelete, "/reservas/" + uuid, "", map[string]string{"X-Pessoa": "an" + cru + "a"}},
			{"X-Pessoa em livres", http.MethodGet, "/salas/azul/livres?dia=2027-03-10", "", map[string]string{"X-Pessoa": "an" + cru + "a"}},
			{"Chave-Pedido", http.MethodPost, "/reservas", pedido, map[string]string{"X-Pessoa": "ana", "Chave-Pedido": "k" + cru}},
		}
		for _, c := range casos {
			t.Run(nome+" em "+c.rota, func(t *testing.T) {
				resposta := chamar(t, app, c.metodo, c.caminho, c.corpo, c.cabecalhos)

				var r respostaErroJSON
				if resposta.Code >= 500 || resposta.Code < 400 ||
					resposta.Header().Get("Content-Type") != "application/json" ||
					json.Unmarshal(resposta.Body.Bytes(), &r) != nil || r.Erro == "" {
					t.Fatalf("veio %d %q %s", resposta.Code, resposta.Header().Get("Content-Type"), corpoDe(resposta))
				}
			})
		}
		t.Run(nome+" em X-Pessoa no /saude", func(t *testing.T) {
			resposta := chamar(t, app, http.MethodGet, "/saude", "", map[string]string{"X-Pessoa": "an" + cru + "a"})

			if resposta.Code != http.StatusOK {
				t.Fatalf("veio %d %s", resposta.Code, corpoDe(resposta))
			}
		})
	}
}

type respostaErroJSON struct {
	Erro string `json:"erro"`
}

// chamar é como pedir, mas devolve a resposta inteira, para conferir cabeçalhos.
func chamar(t *testing.T, app http.Handler, metodo, caminho, corpo string, cabecalhos map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	pedido := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	for nome, valor := range cabecalhos {
		pedido.Header[nome] = []string{valor} // sem Set: o valor inválido tem de chegar como veio
	}
	resposta := httptest.NewRecorder()
	app.ServeHTTP(resposta, pedido)
	return resposta
}

func corpoDe(r *httptest.ResponseRecorder) string { return strings.TrimSpace(r.Body.String()) }

func TestCaminhoComBarraDobradaContinuaRedirecionando(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct{ caminho, destino string }{
		{"/salas//azul/livres", "/salas/azul/livres"},
		{"/nada//x", "/nada/x"},
		{"/reservas/a/../b", "/reservas/b"},
	}
	for _, c := range casos {
		t.Run(c.caminho, func(t *testing.T) {
			resposta := chamar(t, app, http.MethodGet, c.caminho, "", nil)

			if resposta.Code != http.StatusTemporaryRedirect || resposta.Header().Get("Location") != c.destino {
				t.Fatalf("veio %d Location=%q", resposta.Code, resposta.Header().Get("Location"))
			}
		})
	}
}

func TestCampoNuloAusenteOuVazioDa422DizendoOQueFalta(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	pessoa := map[string]string{"X-Pessoa": "ana"}
	const (
		faltaSala   = `{"erro":"falta o campo \"sala\": informe o nome da sala em texto"}`
		faltaInicio = `{"erro":"falta o campo \"inicio\": informe no formato AAAA-MM-DDTHH:MM"}`
		faltaFim    = `{"erro":"falta o campo \"fim\": informe no formato AAAA-MM-DDTHH:MM"}`
	)
	casos := []struct{ nome, corpo, esperado string }{
		{"sala nula", `{"sala":null,"inicio":"2027-02-23T09:00","fim":"2027-02-23T10:00"}`, faltaSala},
		{"objeto vazio", `{}`, faltaSala},
		{"sala ausente", `{"inicio":"2027-02-23T09:00","fim":"2027-02-23T10:00"}`, faltaSala},
		{"sala vazia", `{"sala":"","inicio":"2027-02-23T09:00","fim":"2027-02-23T10:00"}`, faltaSala},
		{"inicio nulo", `{"sala":"azul","inicio":null,"fim":"2027-02-23T10:00"}`, faltaInicio},
		{"inicio ausente", `{"sala":"azul","fim":"2027-02-23T10:00"}`, faltaInicio},
		{"inicio vazio", `{"sala":"azul","inicio":"","fim":"2027-02-23T10:00"}`, faltaInicio},
		{"fim nulo", `{"sala":"azul","inicio":"2027-02-23T09:00","fim":null}`, faltaFim},
		{"fim ausente", `{"sala":"azul","inicio":"2027-02-23T09:00"}`, faltaFim},
		{"fim vazio", `{"sala":"azul","inicio":"2027-02-23T09:00","fim":""}`, faltaFim},
		{"sala que não existe ainda dá 404", `{"sala":"nenhuma","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`,
			`{"erro":"sala não encontrada"}`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			resposta := chamar(t, app, http.MethodPost, "/reservas", c.corpo, pessoa)

			if resposta.Header().Get("Content-Type") != "application/json" || corpoDe(resposta) != c.esperado {
				t.Fatalf("veio %d %q %s", resposta.Code, resposta.Header().Get("Content-Type"), corpoDe(resposta))
			}
			esperado := http.StatusUnprocessableEntity
			if c.esperado == `{"erro":"sala não encontrada"}` {
				esperado = http.StatusNotFound
			}
			if resposta.Code != esperado {
				t.Fatalf("veio %d, esperava %d", resposta.Code, esperado)
			}
		})
	}
}
