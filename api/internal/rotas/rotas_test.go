package rotas_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
	"app/internal/negocio"
	"app/internal/rotas"
)

func TestRespondeQueEstaNoArComOBancoLigado(t *testing.T) {
	t.Parallel()
	codigo, corpo := pedir(t, aplicacao(t, bancoteste.Novo(t), agoraPadrao), http.MethodGet, "/saude", "", nil)

	if codigo != http.StatusOK || corpo != `{"situacao":"ok"}` {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

func TestAvisaQuandoOBancoCai(t *testing.T) {
	t.Parallel()
	banco := bancoteste.Novo(t)
	_ = banco.Close()

	codigo, corpo := pedir(t, aplicacao(t, banco, agoraPadrao), http.MethodGet, "/saude", "", nil)

	if codigo != http.StatusServiceUnavailable || corpo != `{"erro":"banco não responde, tente de novo","situacao":"sem banco"}` {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

// agoraPadrao é 1º de março de 2027, 08:00 em Nova York (13:00 UTC), antes do horário de verão.
var agoraPadrao = time.Date(2027, 3, 1, 13, 0, 0, 0, time.UTC)

type banco interface {
	negocio.Repositorio
	rotas.Banco
}

func aplicacao(t *testing.T, b banco, agora time.Time) http.Handler {
	t.Helper()
	return rotas.Novas(b, negocio.NovasReservas(b, func() time.Time { return agora }))
}

func pedir(t *testing.T, app http.Handler, metodo, caminho, corpo string, cabecalhos map[string]string) (int, string) {
	t.Helper()
	pedido := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	for nome, valor := range cabecalhos {
		pedido.Header.Set(nome, valor)
	}
	resposta := httptest.NewRecorder()
	app.ServeHTTP(resposta, pedido)
	return resposta.Code, strings.TrimSpace(resposta.Body.String())
}
