package dados_test

import (
	"testing"
	"testing/fstest"

	"app/internal/dados"
	"app/internal/dados/bancoteste"
)

func TestRecusaBancoQueNaoResponde(t *testing.T) {
	if _, err := dados.Abrir(t.Context(), "endereço errado"); err == nil {
		t.Fatal("esperava erro")
	}
}

func TestAplicaAsMigracoes(t *testing.T) {
	banco := bancoteste.Novo(t)
	pasta := fstest.MapFS{"99999_cria.sql": {Data: []byte("-- +goose Up\nCREATE TABLE criada (id INT);\n")}}

	if err := dados.Migrar(t.Context(), banco, pasta); err != nil {
		t.Fatal(err)
	}
	if _, err := banco.ExecContext(t.Context(), "INSERT INTO criada VALUES (1)"); err != nil {
		t.Fatal(err)
	}
}
