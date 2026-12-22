package rotas_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app/internal/dados/bancoteste"
	"app/internal/rotas"
)

func TestRespondeQueEstaNoArComOBancoLigado(t *testing.T) {
	codigo, corpo := pedir(t, rotas.Novas(bancoteste.Novo(t)))

	if codigo != http.StatusOK || corpo != `{"situacao":"ok"}` {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

func TestAvisaQuandoOBancoCai(t *testing.T) {
	banco := bancoteste.Novo(t)
	_ = banco.Close()

	codigo, corpo := pedir(t, rotas.Novas(banco))

	if codigo != http.StatusServiceUnavailable || corpo != `{"situacao":"sem banco"}` {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

func pedir(t *testing.T, aplicacao http.Handler) (int, string) {
	t.Helper()
	resposta := httptest.NewRecorder()
	aplicacao.ServeHTTP(resposta, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/saude", nil))
	return resposta.Code, strings.TrimSpace(resposta.Body.String())
}
