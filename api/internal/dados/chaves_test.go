package dados_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
	"app/internal/negocio"
)

func TestGravarChaveDe65CaracteresDevolveErrInternoSemVazarSQLNemPessoa(t *testing.T) {
	banco := bancoteste.Novo(t)
	inicio := time.Date(2027, 3, 10, 14, 0, 0, 0, time.UTC)
	fim := inicio.Add(time.Hour)
	err := banco.NaTravaDaPessoa(t.Context(), "ana-segredo", func(tx negocio.Transacao) error {
		return tx.GravarChave(t.Context(), "ana-segredo", strings.Repeat("a", 65), negocio.ChaveGuardada{
			Resumo: []byte("resumo"),
			Reserva: negocio.Reserva{
				ID:     "00000000-0000-0000-0000-000000000001",
				Sala:   "azul",
				Pessoa: "ana-segredo",
				Inicio: inicio,
				Fim:    fim,
			},
		})
	})

	if !errors.Is(err, negocio.ErrInterno) {
		t.Fatalf("esperava ErrInterno, veio %v", err)
	}
	texto := err.Error()
	if !strings.Contains(texto, "23514") || !strings.Contains(texto, "chaves_tamanho") {
		t.Fatalf("esperava código 23514 e restrição chaves_tamanho, veio %q", texto)
	}
	for _, proibido := range []string{"INSERT", "Failing row", "ana-segredo"} {
		if strings.Contains(texto, proibido) {
			t.Fatalf("erro vazou %q: %q", proibido, texto)
		}
	}
}
