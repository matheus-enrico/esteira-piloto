// Package bancoteste dá a cada teste um banco só dele, já com as migrações.
package bancoteste

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"strings"
	"testing"

	"app/internal/dados"
)

// Novo cria o banco e o apaga no fim do teste.
func Novo(t *testing.T) *sql.DB {
	t.Helper()
	principal := os.Getenv("DATABASE_URL")
	if principal == "" {
		t.Fatal("sem DATABASE_URL: rode por scripts/rodar.sh ou scripts/verificar.sh")
	}
	geral, err := dados.Abrir(t.Context(), principal)
	if err != nil {
		t.Fatal(err)
	}
	nome := "t_" + strings.ToLower(rand.Text())
	if _, err := geral.ExecContext(t.Context(), "CREATE DATABASE "+nome); err != nil {
		t.Fatal(err)
	}
	banco, err := dados.Abrir(t.Context(), trocarBanco(t, principal, nome))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = banco.Close()
		if _, err := geral.ExecContext(context.Background(), "DROP DATABASE "+nome); err != nil {
			t.Error(err)
		}
		_ = geral.Close()
	})
	return banco
}
