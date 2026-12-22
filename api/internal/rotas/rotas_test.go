package rotas

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRespondeQueEstaNoAr(t *testing.T) {
	resposta := pedir(t, novaAplicacao(), http.MethodGet, "/saude", nil)

	if resposta.Code != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", resposta.Code)
	}
	if corpo := strings.TrimSpace(resposta.Body.String()); corpo != `{"situacao":"ok"}` {
		t.Fatalf("corpo inesperado: %s", corpo)
	}
}

func TestRotaInexistenteResponde404EmJSON(t *testing.T) {
	casos := []struct {
		metodo, caminho string
	}{
		{http.MethodGet, "/"},
		{http.MethodGet, "/recados/1"},
		{http.MethodGet, "/recados/"},
		{http.MethodGet, "/recados/1?busca=pao"},
		{http.MethodGet, "/saude/extra"},
		{http.MethodGet, "/RECADOS"},
		{http.MethodHead, "/"},
		{http.MethodHead, "/nao-existe"},
		{http.MethodPost, "/"},
		{http.MethodDelete, "/recados/1"},
		{http.MethodPut, "/nao-existe"},
	}
	for _, caso := range casos {
		t.Run(caso.metodo+" "+caso.caminho, func(t *testing.T) {
			resposta := pedir(t, novaAplicacao(), caso.metodo, caso.caminho, nil)

			conferirErroJSON(t, resposta, http.StatusNotFound, "rota não encontrada: confira o endereço")
			if allow := resposta.Header().Get("Allow"); allow != "" {
				t.Fatalf("404 não devia mandar Allow, veio %q", allow)
			}
		})
	}
}

func conferirErroJSON(t *testing.T, resposta *httptest.ResponseRecorder, codigo int, erro string) {
	t.Helper()
	if resposta.Code != codigo {
		t.Fatalf("esperava %d, veio %d: %s", codigo, resposta.Code, resposta.Body)
	}
	if tipo := resposta.Header().Get("Content-Type"); tipo != "application/json" {
		t.Fatalf("esperava Content-Type de JSON, veio %q", tipo)
	}
	if corpo := strings.TrimSpace(resposta.Body.String()); corpo != `{"erro":"`+erro+`"}` {
		t.Fatalf("corpo inesperado: %s", corpo)
	}
}

func TestMetodoNaoAceitoResponde405EmJSON(t *testing.T) {
	casos := []struct {
		metodo, caminho, allow string
	}{
		{http.MethodDelete, "/recados", "GET, HEAD, POST"},
		{http.MethodPut, "/recados", "GET, HEAD, POST"},
		{http.MethodPatch, "/recados", "GET, HEAD, POST"},
		{http.MethodOptions, "/recados", "GET, HEAD, POST"},
		{http.MethodTrace, "/recados", "GET, HEAD, POST"},
		{http.MethodConnect, "/recados", "GET, HEAD, POST"},
		{http.MethodDelete, "/recados?busca=pao", "GET, HEAD, POST"},
		{http.MethodPost, "/saude", "GET, HEAD"},
		{http.MethodDelete, "/saude", "GET, HEAD"},
		{http.MethodPut, "/saude", "GET, HEAD"},
	}
	for _, caso := range casos {
		t.Run(caso.metodo+" "+caso.caminho, func(t *testing.T) {
			app := novaAplicacao()
			gravado := lerRecado(t, gravar(t, app, `{"texto": "Comprar pão"}`))

			resposta := pedir(t, app, caso.metodo, caso.caminho, nil)

			conferirErroJSON(t, resposta, http.StatusMethodNotAllowed, "método não aceito nesta rota: use "+caso.allow)
			if permitidos := resposta.Header().Get("Allow"); permitidos != caso.allow {
				t.Fatalf("esperava Allow %q, veio %q", caso.allow, permitidos)
			}
			if lista := listar(t, app); len(lista) != 1 || lista[0] != gravado {
				t.Fatalf("método recusado alterou os recados: %+v", lista)
			}
		})
	}
}

func TestRedirecionamentoDeEnderecoNaoViraErroEmJSON(t *testing.T) {
	casos := []struct {
		metodo, caminho, destino string
	}{
		{http.MethodGet, "/x/../recados", "/recados"},
		{http.MethodGet, "/x/../nao-existe", "/nao-existe"},
		{http.MethodGet, "//nao-existe", "/nao-existe"},
		{http.MethodDelete, "//recados", "/recados"},
	}
	for _, caso := range casos {
		t.Run(caso.metodo+" "+caso.caminho, func(t *testing.T) {
			resposta := pedir(t, novaAplicacao(), caso.metodo, caso.caminho, nil)

			if resposta.Code != http.StatusTemporaryRedirect {
				t.Fatalf("esperava 307, veio %d: %s", resposta.Code, resposta.Body)
			}
			if destino := resposta.Header().Get("Location"); destino != caso.destino {
				t.Fatalf("esperava Location %q, veio %q", caso.destino, destino)
			}
			if strings.Contains(resposta.Body.String(), `"erro"`) {
				t.Fatalf("redirecionamento 307 não devia devolver erro em JSON: %s", resposta.Body)
			}
		})
	}
}

func TestPostEmRotaInexistenteResponde404EmJSONSemGravarNemGastarId(t *testing.T) {
	for _, caminho := range []string{"/recados/", "/recados/1"} {
		t.Run(caminho, func(t *testing.T) {
			app := novaAplicacao()

			resposta := pedir(t, app, http.MethodPost, caminho, strings.NewReader(`{"texto": "Comprar pão"}`))

			conferirErroJSON(t, resposta, http.StatusNotFound, "rota não encontrada: confira o endereço")
			if lista := listar(t, app); len(lista) != 0 {
				t.Fatalf("nada devia ser gravado, a lista tem %+v", lista)
			}
			if recado := lerRecado(t, gravar(t, app, `{"texto": "válido"}`)); recado.ID != 1 {
				t.Fatalf("rota inexistente não devia gastar id: veio %+v", recado)
			}
		})
	}
}

func TestMetodoNaoAceitoComCorpoValidoNaoGravaNemGastaId(t *testing.T) {
	for _, metodo := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run(metodo, func(t *testing.T) {
			app := novaAplicacao()

			resposta := pedir(t, app, metodo, "/recados", strings.NewReader(`{"texto": "Comprar pão"}`))

			conferirErroJSON(t, resposta, http.StatusMethodNotAllowed, "método não aceito nesta rota: use GET, HEAD, POST")
			if allow := resposta.Header().Get("Allow"); allow != "GET, HEAD, POST" {
				t.Fatalf("esperava Allow %q, veio %q", "GET, HEAD, POST", allow)
			}
			if lista := listar(t, app); len(lista) != 0 {
				t.Fatalf("nada devia ser gravado, a lista tem %+v", lista)
			}
			if recado := lerRecado(t, gravar(t, app, `{"texto": "válido"}`)); recado.ID != 1 {
				t.Fatalf("método recusado não devia gastar id: veio %+v", recado)
			}
		})
	}
}

func TestHeadNasRotasAceitasResponde200ComJSON(t *testing.T) {
	for _, caminho := range []string{"/recados", "/saude"} {
		t.Run(caminho, func(t *testing.T) {
			resposta := pedir(t, novaAplicacao(), http.MethodHead, caminho, nil)

			if resposta.Code != http.StatusOK {
				t.Fatalf("esperava 200, veio %d", resposta.Code)
			}
			if tipo := resposta.Header().Get("Content-Type"); tipo != "application/json" {
				t.Fatalf("esperava Content-Type de JSON, veio %q", tipo)
			}
		})
	}
}
