package rotas_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app/internal/dados/bancoteste"
)

func TestRotaQueNaoExisteDa404EmJSON(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for _, caminho := range []string{"/nada", "/reservas/a/b", "/salas/azul"} {
		t.Run(caminho, func(t *testing.T) {
			resposta := chamar(t, app, http.MethodGet, caminho, "", nil)

			if resposta.Code != http.StatusNotFound || corpoDe(resposta) != `{"erro":"rota não encontrada"}` ||
				resposta.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("veio %d %q %s", resposta.Code, resposta.Header().Get("Content-Type"), corpoDe(resposta))
			}
		})
	}
}

func TestMetodoQueNaoExisteDa405EmJSONComAllow(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct{ metodo, caminho, allow string }{
		{http.MethodPut, "/reservas", "GET, HEAD, POST"},
		{http.MethodPost, "/saude", "GET, HEAD"},
		{http.MethodGet, "/reservas/2c1b3f2e-0000-4000-8000-000000000000", "DELETE"},
		{http.MethodDelete, "/salas/azul/livres", "GET, HEAD"},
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
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	grande := `{}` + strings.Repeat(" ", 5000)
	pessoa := map[string]string{"X-Pessoa": "ana"}
	casos := []struct{ metodo, caminho string }{
		{http.MethodGet, "/reservas"},
		{http.MethodDelete, "/reservas/2c1b3f2e-0000-4000-8000-000000000000"},
		{http.MethodGet, "/salas/azul/livres?dia=2027-03-10"},
		{http.MethodGet, "/saude"},
	}
	for _, c := range casos {
		t.Run(c.metodo+" "+c.caminho, func(t *testing.T) {
			resposta := chamar(t, app, c.metodo, c.caminho, grande, pessoa)

			if resposta.Code != http.StatusRequestEntityTooLarge || corpoDe(resposta) != `{"erro":"corpo maior que 4 KB"}` {
				t.Fatalf("veio %d %s", resposta.Code, corpoDe(resposta))
			}
		})
	}
	t.Run("sem X-Pessoa dá 401 antes de olhar o corpo", func(t *testing.T) {
		resposta := chamar(t, app, http.MethodGet, "/reservas", grande, nil)

		if resposta.Code != http.StatusUnauthorized {
			t.Fatalf("veio %d %s", resposta.Code, corpoDe(resposta))
		}
	})
	t.Run("até 4 KB o corpo é ignorado", func(t *testing.T) {
		resposta := chamar(t, app, http.MethodGet, "/reservas", strings.Repeat(" ", 4096), pessoa)

		if resposta.Code != http.StatusOK {
			t.Fatalf("veio %d %s", resposta.Code, corpoDe(resposta))
		}
	})
}

func TestTextoInvalidoEmQualquerRotaNuncaDa500(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	pedido := `{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`
	ruins := map[string]string{"UTF-8 inválido": "%ff", "NUL": "%00", "controle": "%01", "DEL": "%7f"}
	crus := map[string]string{"UTF-8 inválido": "\xff", "NUL": "\x00", "controle": "\x01", "DEL": "\x7f"}
	for nome, ruim := range ruins {
		cru := crus[nome]
		casos := []struct {
			rota, metodo, caminho, corpo string
			cabecalhos                   map[string]string
		}{
			{"sala em livres", http.MethodGet, "/salas/" + ruim + "/livres?dia=2027-03-10", "", map[string]string{"X-Pessoa": "ana"}},
			{"dia em livres", http.MethodGet, "/salas/azul/livres?dia=" + ruim, "", map[string]string{"X-Pessoa": "ana"}},
			{"id ao cancelar", http.MethodDelete, "/reservas/" + ruim, "", map[string]string{"X-Pessoa": "ana"}},
			{"sala ao reservar", http.MethodPost, "/reservas", `{"sala":"az` + cru + `ul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`, map[string]string{"X-Pessoa": "ana"}},
			{"X-Pessoa ao reservar", http.MethodPost, "/reservas", pedido, map[string]string{"X-Pessoa": "an" + cru + "a"}},
			{"X-Pessoa ao listar", http.MethodGet, "/reservas", "", map[string]string{"X-Pessoa": "an" + cru + "a"}},
			{"X-Pessoa ao cancelar", http.MethodDelete, "/reservas/2c1b3f2e-0000-4000-8000-000000000000", "", map[string]string{"X-Pessoa": "an" + cru + "a"}},
			{"X-Pessoa em livres", http.MethodGet, "/salas/azul/livres?dia=2027-03-10", "", map[string]string{"X-Pessoa": "an" + cru + "a"}},
			{"Chave-Pedido", http.MethodPost, "/reservas", pedido, map[string]string{"X-Pessoa": "ana", "Chave-Pedido": "k" + cru}},
		}
		for _, c := range casos {
			t.Run(nome+" em "+c.rota, func(t *testing.T) {
				resposta := chamar(t, app, c.metodo, c.caminho, c.corpo, c.cabecalhos)

				if resposta.Code >= 500 || resposta.Code < 400 || !strings.HasPrefix(corpoDe(resposta), `{"erro":"`) {
					t.Fatalf("veio %d %s", resposta.Code, corpoDe(resposta))
				}
			})
		}
	}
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
	resposta := chamar(t, aplicacao(t, bancoteste.Novo(t), agoraPadrao), http.MethodGet, "/salas//azul/livres", "", nil)

	if resposta.Code != http.StatusTemporaryRedirect || resposta.Header().Get("Location") != "/salas/azul/livres" {
		t.Fatalf("veio %d Location=%q", resposta.Code, resposta.Header().Get("Location"))
	}
}
