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
	for _, caminho := range []string{"/", "/recados/1"} {
		t.Run(caminho, func(t *testing.T) {
			resposta := pedir(t, novaAplicacao(), http.MethodGet, caminho, nil)

			conferirErroJSON(t, resposta, http.StatusNotFound, "rota não encontrada: confira o endereço")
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
	for _, metodo := range []string{http.MethodDelete, http.MethodPut} {
		t.Run(metodo, func(t *testing.T) {
			resposta := pedir(t, novaAplicacao(), metodo, "/recados", nil)

			conferirErroJSON(t, resposta, http.StatusMethodNotAllowed, "método não aceito nesta rota: use GET, HEAD, POST")
			if permitidos := resposta.Header().Get("Allow"); permitidos != "GET, HEAD, POST" {
				t.Fatalf("esperava Allow com os métodos aceitos, veio %q", permitidos)
			}
		})
	}
}

func TestEnderecoComPontosRedirecionaSemVirarErro(t *testing.T) {
	resposta := pedir(t, novaAplicacao(), http.MethodGet, "/x/../recados", nil)

	if resposta.Code != http.StatusTemporaryRedirect {
		t.Fatalf("esperava 307, veio %d: %s", resposta.Code, resposta.Body)
	}
	if destino := resposta.Header().Get("Location"); destino != "/recados" {
		t.Fatalf("esperava redirecionar para /recados, veio %q", destino)
	}
	if !strings.Contains(resposta.Body.String(), "/recados") {
		t.Fatalf("o corpo do redirecionamento devia citar o destino: %q", resposta.Body)
	}
}
