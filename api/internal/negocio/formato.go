package negocio

import (
	"regexp"
	"time"
	_ "time/tzdata" // o fuso de Nova York não depende do sistema onde roda, nem nos testes
)

// Todo texto é conferido antes de ir ao banco: o Postgres recusa UTF-8 inválido e NUL com erro (22021).
var (
	formatoPessoa = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	formatoSala   = regexp.MustCompile(`^[a-z]{1,20}$`)
	// Só a forma com hífens, que é a que a aplicação devolve; as outras que o Postgres aceita dão 404.
	formatoID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// Fuso é o dos horários das salas.
var Fuso = carregarFuso()

func carregarFuso() *time.Location {
	fuso, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err) // time/tzdata vai junto no binário: só falha por erro de programação
	}
	return fuso
}

const formatoHorario = "2006-01-02T15:04"

// lerHorario aceita "AAAA-MM-DDTHH:MM", na hora de Nova York.
func lerHorario(campo, texto string) (time.Time, error) {
	if texto == "" {
		return time.Time{}, ErrValidacao{Regra: `falta o campo "` + campo + `": informe no formato AAAA-MM-DDTHH:MM`}
	}
	t, err := time.ParseInLocation(formatoHorario, texto, Fuso)
	if err != nil {
		return time.Time{}, ErrValidacao{Regra: campo + " deve estar no formato AAAA-MM-DDTHH:MM"}
	}
	return t, nil
}
