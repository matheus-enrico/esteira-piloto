package dados

import (
	_ "github.com/jackc/pgx/v5/stdlib" // liga o PostgreSQL ao database/sql
	"github.com/pressly/goose/v3"
)

const (
	driver  = "pgx"
	dialeto = goose.DialectPostgres
)
