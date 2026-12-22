package dados

import (
	"embed"
	"io/fs"
)

//go:embed migracoes/*.sql
var arquivos embed.FS

// Migracoes devolve as migrações da aplicação, para entregar a Abrir.
func Migracoes() fs.FS {
	pasta, err := fs.Sub(arquivos, "migracoes")
	if err != nil {
		panic(err) // o caminho é fixo: só falha por erro de programação
	}
	return pasta
}
