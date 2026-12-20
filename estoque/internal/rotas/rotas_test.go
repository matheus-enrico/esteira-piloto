package rotas_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app/internal/dados"
	"app/internal/dados/bancoteste"
	"app/internal/negocio"
	"app/internal/rotas"
)

func TestRespondeQueEstaNoArComOBancoLigado(t *testing.T) {
	codigo, corpo := pedir(t, aplicacao(t), http.MethodGet, "/saude", "")

	if codigo != http.StatusOK || corpo != `{"situacao":"ok"}` {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

func TestAvisaQuandoOBancoCai(t *testing.T) {
	banco := bancoteste.Novo(t)
	_ = banco.Close()

	codigo, corpo := pedir(t, montar(banco), http.MethodGet, "/saude", "")

	if codigo != http.StatusServiceUnavailable || corpo != `{"situacao":"sem banco"}` {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

func aplicacao(t *testing.T) http.Handler {
	t.Helper()
	return montar(bancoteste.Novo(t))
}

func montar(banco *sql.DB) http.Handler {
	return rotas.Novas(banco, negocio.NovoEstoque(dados.NovosProdutos(banco)))
}

func pedir(t *testing.T, aplicacao http.Handler, metodo, caminho, corpo string) (int, string) {
	t.Helper()
	resposta := httptest.NewRecorder()
	aplicacao.ServeHTTP(resposta, httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo)))
	return resposta.Code, strings.TrimSpace(resposta.Body.String())
}
