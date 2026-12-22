// Package dados guarda e busca as informações no banco.
package dados

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pressly/goose/v3"
)

const (
	conexoesMax    = 20
	esperaMigracao = time.Second
	prazoMigracao  = 2 * time.Second
	vidaDaConexao  = 5 * time.Minute
)

// Banco é o banco da aplicação. Enquanto as migrações não entram, todo método devolve
// negocio.ErrIndisponivel sem tocar nas tabelas.
type Banco struct {
	db       *sql.DB
	pronto   atomic.Bool
	parar    context.CancelFunc
	migrando sync.WaitGroup
	fechar   sync.Once
}

// Abrir prepara o banco sem esperar que ele responda: as migrações são tentadas em segundo
// plano, a cada segundo, até entrarem. Só devolve erro se o endereço ou as migrações forem inválidos.
func Abrir(ctx context.Context, endereco string, migracoes fs.FS) (*Banco, error) {
	db, err := sql.Open(driver, endereco)
	if err != nil {
		return nil, fmt.Errorf("abrir o banco: %w", err)
	}
	// Acima de 20 conexões o banco recusa (53300); a fila do database/sql respeita o prazo do pedido.
	db.SetMaxOpenConns(conexoesMax)
	db.SetMaxIdleConns(conexoesMax)
	db.SetConnMaxLifetime(vidaDaConexao)
	provedor, err := goose.NewProvider(dialeto, db, migracoes)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("ler as migrações: %w", err), db.Close())
	}
	ctx, parar := context.WithCancel(context.WithoutCancel(ctx))
	b := &Banco{db: db, parar: parar}
	b.migrando.Go(func() { b.migrarAteConseguir(ctx, provedor) })
	return b, nil
}

func (b *Banco) migrarAteConseguir(ctx context.Context, provedor *goose.Provider) {
	for {
		tentativa, cancelar := context.WithTimeout(ctx, prazoMigracao)
		_, err := provedor.Up(tentativa)
		cancelar()
		if err == nil {
			b.pronto.Store(true)
			return
		}
		slog.Warn("migrações ainda não aplicadas", "erro", traduzir(err))
		select {
		case <-ctx.Done():
			return
		case <-time.After(esperaMigracao):
		}
	}
}

// Pronto diz se as migrações já entraram.
func (b *Banco) Pronto() bool { return b.pronto.Load() }

// PingContext diz se o banco responde.
func (b *Banco) PingContext(ctx context.Context) error { return traduzir(b.db.PingContext(ctx)) }

// Stats mostra o pool de conexões.
func (b *Banco) Stats() sql.DBStats { return b.db.Stats() }

// Close para as migrações e fecha as conexões.
func (b *Banco) Close() error {
	var err error
	b.fechar.Do(func() {
		b.parar()
		b.migrando.Wait()
		err = b.db.Close()
	})
	return err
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
