// Package dados guarda e busca as informações no banco.
package dados

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

//go:embed all:migracoes
var arquivos embed.FS

// Abrir liga no banco e aplica as migrações que faltam.
func Abrir(ctx context.Context, endereco string) (*sql.DB, error) {
	banco, err := sql.Open(driver, endereco)
	if err != nil {
		return nil, fmt.Errorf("abrir o banco: %w", err)
	}
	pasta, err := fs.Sub(arquivos, "migracoes")
	if err == nil {
		err = Migrar(ctx, banco, pasta)
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("aplicar as migrações: %w", err), banco.Close())
	}
	return banco, nil
}

// Migrar aplica os arquivos da pasta que ainda não foram aplicados, em ordem.
func Migrar(ctx context.Context, banco *sql.DB, pasta fs.FS) error {
	provedor, err := goose.NewProvider(dialeto, banco, pasta)
	if errors.Is(err, goose.ErrNoMigrations) {
		return banco.PingContext(ctx)
	}
	if err == nil {
		_, err = provedor.Up(ctx)
	}
	return err
}
