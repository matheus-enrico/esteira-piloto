package dados

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"app/internal/negocio"
)

// NaTravaDaPessoa abre a transação, pega a trava da pessoa e roda fn; faz commit se fn não der erro.
// As travas são da transação e soltam no commit ou no rollback.
func (b *Banco) NaTravaDaPessoa(ctx context.Context, pessoa string, fn func(tx negocio.Transacao) error) error {
	if !b.pronto.Load() {
		return negocio.ErrIndisponivel
	}
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("abrir transação: %w", traduzir(err))
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('pessoa:' || $1, 0))", pessoa); err != nil {
		return fmt.Errorf("travar pessoa: %w", traduzir(err))
	}
	if err := fn(transacao{tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", traduzir(err))
	}
	return nil
}

// transacao só usa a própria transação, nunca o pool: uma segunda conexão com a trava na mão esgota o pool.
type transacao struct{ tx *sql.Tx }

func (t transacao) SalaExiste(ctx context.Context, sala string) (bool, error) {
	var existe bool
	err := t.tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM salas WHERE nome = $1)", sala).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("buscar sala: %w", traduzir(err))
	}
	return existe, nil
}

func (t transacao) ContarFuturas(ctx context.Context, pessoa string, agora time.Time) (int, error) {
	var n int
	err := t.tx.QueryRowContext(ctx,
		"SELECT count(*) FROM reservas WHERE pessoa = $1 AND lower(periodo) > $2", pessoa, agora).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("contar futuras: %w", traduzir(err))
	}
	return n, nil
}

// TravarSala vem sempre depois da trava da pessoa, uma sala por transação: assim ninguém espera a sala
// segurando algo que outro espera. Sem ela, o EXCLUDE de duas transações se espera e dá deadlock.
func (t transacao) TravarSala(ctx context.Context, sala string) error {
	if _, err := t.tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('sala:' || $1, 0))", sala); err != nil {
		return fmt.Errorf("travar sala: %w", traduzir(err))
	}
	return nil
}

func (t transacao) Inserir(ctx context.Context, r negocio.Reserva) (string, error) {
	var id string
	err := t.tx.QueryRowContext(ctx,
		"INSERT INTO reservas (sala, pessoa, periodo) VALUES ($1, $2, tstzrange($3, $4, '[)')) RETURNING id",
		r.Sala, r.Pessoa, r.Inicio, r.Fim).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("inserir reserva: %w", traduzir(err))
	}
	return id, nil
}
