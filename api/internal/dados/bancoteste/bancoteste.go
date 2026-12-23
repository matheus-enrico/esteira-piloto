// Package bancoteste dá a cada teste um banco só dele.
package bancoteste

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"app/internal/dados"
)

// vagas limita quantos bancos existem ao mesmo tempo num pacote: cada um abre até 20 conexões e o Postgres
// dos testes aceita 200, divididas com o outro pacote. Teste em paralelo usa um banco só: com dois, um
// esperaria a vaga do outro.
var vagas = make(chan struct{}, 6)

// Endereco cria um banco vazio, sem migrações, e o apaga no fim do teste.
func Endereco(t *testing.T) string {
	t.Helper()
	principal := os.Getenv("DATABASE_URL")
	if principal == "" {
		t.Fatal("sem DATABASE_URL: rode por scripts/rodar.sh ou scripts/verificar.sh")
	}
	vagas <- struct{}{}
	t.Cleanup(func() { <-vagas })
	geral, err := sql.Open("pgx", principal)
	if err != nil {
		t.Fatal(err)
	}
	nome := "t_" + strings.ToLower(rand.Text())
	if _, err := geral.ExecContext(t.Context(), "CREATE DATABASE "+nome); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := geral.ExecContext(context.Background(), "DROP DATABASE "+nome+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
		_ = geral.Close()
	})
	return trocarBanco(t, principal, nome)
}

// Novo abre, do jeito da aplicação, um banco só do teste e espera as migrações entrarem.
func Novo(t *testing.T) *dados.Banco {
	t.Helper()
	return Abrir(t, Endereco(t))
}

// Abrir abre o endereço do jeito da aplicação e espera as migrações entrarem.
func Abrir(t *testing.T, endereco string) *dados.Banco {
	t.Helper()
	banco, err := dados.Abrir(t.Context(), endereco, dados.Migracoes())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	for limite := time.Now().Add(10 * time.Second); !banco.Pronto(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(limite) {
			t.Fatal("as migrações não entraram em 10 s")
		}
	}
	return banco
}
