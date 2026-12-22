package dados

import (
	"context"
	"fmt"
	"time"

	"app/internal/negocio"
)

// ListarFuturas não pega trava: lê o que já foi gravado.
func (b *Banco) ListarFuturas(ctx context.Context, pessoa string, agora time.Time) ([]negocio.Reserva, error) {
	if !b.pronto.Load() {
		return nil, negocio.ErrIndisponivel
	}
	linhas, err := b.db.QueryContext(ctx,
		"SELECT id, sala, lower(periodo), upper(periodo) FROM reservas WHERE pessoa = $1 AND lower(periodo) > $2 ORDER BY lower(periodo)",
		pessoa, agora)
	if err != nil {
		return nil, fmt.Errorf("listar reservas: %w", traduzir(err))
	}
	defer func() { _ = linhas.Close() }()
	lista := []negocio.Reserva{}
	for linhas.Next() {
		r := negocio.Reserva{Pessoa: pessoa}
		if err := linhas.Scan(&r.ID, &r.Sala, &r.Inicio, &r.Fim); err != nil {
			return nil, fmt.Errorf("ler reserva: %w", traduzir(err))
		}
		lista = append(lista, r)
	}
	if err := linhas.Err(); err != nil {
		return nil, fmt.Errorf("listar reservas: %w", traduzir(err))
	}
	return lista, nil
}

// ApagarFutura não pega trava: o DELETE já confere dono e horário na mesma instrução.
func (b *Banco) ApagarFutura(ctx context.Context, pessoa, id string, agora time.Time) (bool, error) {
	if !b.pronto.Load() {
		return false, negocio.ErrIndisponivel
	}
	resultado, err := b.db.ExecContext(ctx,
		"DELETE FROM reservas WHERE id = $1 AND pessoa = $2 AND lower(periodo) > $3", id, pessoa, agora)
	if err != nil {
		return false, fmt.Errorf("apagar reserva: %w", traduzir(err))
	}
	n, err := resultado.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("apagar reserva: %w", traduzir(err))
	}
	return n == 1, nil
}

// ExisteDaPessoa serve para separar a reserva começada (409) da alheia ou inexistente (404).
func (b *Banco) ExisteDaPessoa(ctx context.Context, pessoa, id string) (bool, error) {
	if !b.pronto.Load() {
		return false, negocio.ErrIndisponivel
	}
	var existe bool
	err := b.db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM reservas WHERE id = $1 AND pessoa = $2)", id, pessoa).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("buscar reserva: %w", traduzir(err))
	}
	return existe, nil
}
