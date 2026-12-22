package bancoteste

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"app/internal/dados"
)

// MigracoesComTrava são as migrações da aplicação mais uma última que falha até o teste gravar uma linha
// em liberado: com o banco no ar, as tabelas existem e a aplicação ainda não terminou de migrar.
func MigracoesComTrava(t *testing.T) fs.FS {
	t.Helper()
	pasta := fstest.MapFS{
		"99999_espera.sql": {Data: []byte("-- +goose Up\nSELECT 1 / (SELECT count(*) FROM liberado);\n")},
	}
	entradas, err := fs.ReadDir(dados.Migracoes(), ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		conteudo, err := fs.ReadFile(dados.Migracoes(), e.Name())
		if err != nil {
			t.Fatal(err)
		}
		pasta[e.Name()] = &fstest.MapFile{Data: conteudo}
	}
	return pasta
}
