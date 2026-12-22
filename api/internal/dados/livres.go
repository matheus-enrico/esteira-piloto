package dados

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"app/internal/negocio"
)

// OcupadosDaSala parte de salas e junta as reservas com LEFT JOIN: assim a sala é conferida mesmo num dia
// sem reservas. Nenhuma linha: a sala não existe. Uma linha com NULL: existe e o dia está vazio.
// O && com a sala usa o índice do EXCLUDE. Não pega trava: lê o que já foi gravado.
func (b *Banco) OcupadosDaSala(ctx context.Context, sala string, inicio, fim time.Time) (bool, []negocio.Intervalo, error) {
	if !b.pronto.Load() {
		return false, nil, negocio.ErrIndisponivel
	}
	linhas, err := b.db.QueryContext(ctx,
		`SELECT lower(r.periodo), upper(r.periodo) FROM salas s
		 LEFT JOIN reservas r ON r.sala = s.nome AND r.periodo && tstzrange($2, $3, '[)')
		 WHERE s.nome = $1 ORDER BY lower(r.periodo)`,
		sala, inicio, fim)
	if err != nil {
		return false, nil, fmt.Errorf("buscar ocupados: %w", traduzir(err))
	}
	defer func() { _ = linhas.Close() }()
	existe := false
	ocupados := []negocio.Intervalo{}
	for linhas.Next() {
		existe = true
		var de, ate sql.NullTime
		if err := linhas.Scan(&de, &ate); err != nil {
			return false, nil, fmt.Errorf("ler ocupado: %w", traduzir(err))
		}
		if de.Valid && ate.Valid {
			ocupados = append(ocupados, negocio.Intervalo{Inicio: de.Time, Fim: ate.Time})
		}
	}
	if err := linhas.Err(); err != nil {
		return false, nil, fmt.Errorf("buscar ocupados: %w", traduzir(err))
	}
	return existe, ocupados, nil
}
