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

	"github.com/jackc/pgx/v5"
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
// plano, a cada segundo, até entrarem ou até o Close. Só devolve erro se o endereço não puder ser lido
// ou se não houver migrações.
func Abrir(ctx context.Context, endereco string, migracoes fs.FS) (*Banco, error) {
	// O texto do erro do pgx pode repetir o endereço, com a senha: não vai adiante.
	if _, err := pgx.ParseConfig(endereco); err != nil {
		return nil, errors.New("abrir o banco: endereço inválido em DATABASE_URL")
	}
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

// O ticker é criado antes do laço: uma tentativa travada gasta o prazo de 2 s e a próxima sai no
// tique já vencido, logo em seguida, em vez de esperar mais 1 s depois dela.
func (b *Banco) migrarAteConseguir(ctx context.Context, provedor *goose.Provider) {
	tique := time.NewTicker(esperaMigracao)
	defer tique.Stop()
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
		case <-tique.C:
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

// Migrar aplica os arquivos da pasta que ainda não foram aplicados, em ordem. O erro sai traduzido: o do
// goose repete o SQL e o nome do arquivo.
func Migrar(ctx context.Context, banco *sql.DB, pasta fs.FS) error {
	provedor, err := goose.NewProvider(dialeto, banco, pasta)
	if errors.Is(err, goose.ErrNoMigrations) {
		return traduzir(banco.PingContext(ctx))
	}
	if err != nil {
		return errors.New("migrar: as migrações não puderam ser lidas")
	}
	if _, err := provedor.Up(ctx); err != nil {
		return fmt.Errorf("migrar: %w", traduzir(err))
	}
	return nil
}
