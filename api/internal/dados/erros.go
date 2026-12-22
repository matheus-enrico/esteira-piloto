package dados

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"app/internal/negocio"
)

// traduzir decide pelo SQLSTATE: sem ele, o banco nem chegou a responder (recusa, corte, prazo) e é
// indisponibilidade; com um código não previsto, é defeito nosso. Do erro do Postgres só se leem o código
// e a restrição: Detail e Message trazem a linha gravada, com a pessoa.
func traduzir(err error) error {
	if err == nil {
		return nil
	}
	// Sem linha não é banco fora do ar: devia ter sido tratado onde aconteceu, então é defeito nosso.
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("sem linha não tratado: %w", negocio.ErrInterno)
	}
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		// O texto de quem embrulhou (o goose, por exemplo) pode trazer o SQL: guarda-se só o tipo da causa.
		return fmt.Errorf("sem resposta do banco (%T): %w", causa(err), negocio.ErrIndisponivel)
	}
	switch {
	case pg.Code == "23P01":
		return negocio.ErrSobreposicao
	case pg.Code == "23503" && pg.ConstraintName == "reservas_sala_fkey":
		return negocio.ErrNaoEncontrada
	case indisponivel(pg.Code):
		return fmt.Errorf("sqlstate %s: %w", pg.Code, negocio.ErrIndisponivel)
	}
	return fmt.Errorf("sqlstate %s %s: %w", pg.Code, pg.ConstraintName, negocio.ErrInterno)
}

// indisponivel: conexão (08), deadlock e serialização (40), recursos (53), banco reiniciando (57), sistema (58).
func indisponivel(codigo string) bool {
	if len(codigo) < 2 {
		return false
	}
	switch codigo[:2] {
	case "08", "40", "53", "57", "58":
		return true
	}
	return false
}

func causa(err error) error {
	for {
		dentro := errors.Unwrap(err)
		if dentro == nil {
			return err
		}
		err = dentro
	}
}
