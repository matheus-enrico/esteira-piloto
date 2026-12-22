package rotas

import (
	"net/http"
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
