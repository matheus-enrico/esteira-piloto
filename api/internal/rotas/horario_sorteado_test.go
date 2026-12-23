package rotas_test

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"app/internal/dados/bancoteste"
)

// horarioSorteado guarda dia e minutos separados: as regras são conferidas com contas de inteiros, sem as do código.
type horarioSorteado struct {
	DiaDeAgora    string
	Agora         int // minutos desde a meia-noite, como De e Ate
	DiaDe, DiaAte string
	De, Ate       int
}

func (h horarioSorteado) agora() time.Time { return instante(h.DiaDeAgora + "T" + relogioDe(h.Agora)) }
func (h horarioSorteado) inicio() string   { return h.DiaDe + "T" + relogioDe(h.De) }
func (h horarioSorteado) fim() string      { return h.DiaAte + "T" + relogioDe(h.Ate) }

// duracao é entre os instantes, porque a madrugada da mudança de hora tem uma hora a mais ou a menos.
func (h horarioSorteado) duracao() time.Duration { return instante(h.fim()).Sub(instante(h.inicio())) }

func TestHorarioSorteadoSoEntraDentroDasRegras(t *testing.T) {
	t.Parallel()
	endereco := bancoteste.Endereco(t)
	banco, direto := bancoteste.Abrir(t, endereco), conectar(t, endereco)
	aceitos := 0
	for range 1000 {
		h := sortearHorario(t)
		quebradas := h.regrasQuebradas()

		app := aplicacao(t, banco, h.agora())
		codigo, r := reservarComo(t, app, "ana", "azul", h.inicio(), h.fim())

		if len(quebradas) == 0 {
			aceitos++
			if codigo != http.StatusCreated || r.Inicio != comFuso(h.inicio()) || r.Fim != comFuso(h.fim()) {
				t.Fatalf("%+v cumpre as regras e deu %d %+v", h, codigo, r)
			}
			if codigo, corpo := cancelarComo(t, app, "ana", r.ID); codigo != http.StatusNoContent {
				t.Fatalf("%+v: cancelar deu %d %s", h, codigo, corpo)
			}
		} else if codigo != http.StatusUnprocessableEntity ||
			!slices.ContainsFunc(quebradas, func(regra string) bool { return strings.Contains(r.Erro, regra) }) {
			t.Fatalf("%+v deu %d %+v, esperava 422 por uma destas: %q", h, codigo, r, quebradas)
		}
		conferirNoBanco(t, direto, h)
	}
	if aceitos < 50 {
		t.Fatalf("só %d horários aceitos: o sorteio não prova que os certos entram", aceitos)
	}
}

func sortearHorario(t *testing.T) horarioSorteado {
	t.Helper()
	// Perto das mudanças de hora, de viradas de mês e de ano, e um dia qualquer. comFuso vale até março de 2028.
	hoje := umDe(t, "2027-03-13", "2027-03-14", "2027-11-06", "2027-11-07", "2027-01-31", "2027-02-28", "2027-04-30", "2027-10-02",
		somarDias("2027-01-01", sortear(t, 330)))
	h := horarioSorteado{DiaDeAgora: hoje, Agora: umDe(t, sortear(t, 24*60), 15*entre(t, 28, 87))}
	h.DiaDe = somarDias(hoje, umDe(t, -1, 0, 0, 0, 1, 7, 8, 9, 30, 88, 89, 90, 90, 91, entre(t, 1, 90), entre(t, 1, 90)))
	h.De = umDe(t, 0, 6*60+45, 7*60, 7*60, 18*60, 21*60+45, 22*60, 15*sortear(t, 96), 15*entre(t, 28, 80), 15*entre(t, 28, 80), 15*entre(t, 28, 80))
	if sortear(t, 4) == 0 { // em volta de agora
		h.DiaDe, h.De = hoje, min(max(h.Agora+umDe(t, -15, -1, 0, 0, 1, 15), 0), 24*60-1)
	}
	h.Ate = h.De + umDe(t, -15, 0, 15, 15, 30, 60, 4*60, 4*60, 4*60+15, 15*entre(t, 1, 16), 15*entre(t, 1, 16))
	if sortear(t, 8) == 0 { // fora da grade
		h.Ate += entre(t, -14, 14)
	}
	h.DiaAte = h.DiaDe
	if sortear(t, 12) == 0 {
		h.DiaAte = somarDias(h.DiaDe, umDe(t, -1, 1, 31))
	}
	h.Ate = min(max(h.Ate, 0), 24*60-1)
	return h
}

// regrasDoBanco devolve as regras do SPEC que valem para qualquer reserva gravada, com o trecho da mensagem de cada uma.
func (h horarioSorteado) regrasDoBanco() []string {
	var quebradas []string
	for regra, quebrada := range map[string]bool{
		"múltiplos de 15 minutos": h.De%15 != 0 || h.Ate%15 != 0,
		"mesmo dia":               h.DiaDe != h.DiaAte,
		"entre 07:00 e 22:00":     h.De < 7*60 || h.Ate > 22*60,
		"pelo menos 15 minutos":   h.duracao() < 15*time.Minute,
		"no máximo 4 horas":       h.duracao() > 4*time.Hour,
	} {
		if quebrada {
			quebradas = append(quebradas, regra)
		}
	}
	return quebradas
}

// regrasQuebradas soma às do banco as que dependem de agora.
func (h horarioSorteado) regrasQuebradas() []string {
	quebradas := h.regrasDoBanco()
	if h.DiaDe < h.DiaDeAgora || h.DiaDe == h.DiaDeAgora && h.De <= h.Agora {
		quebradas = append(quebradas, "passado")
	}
	if h.DiaDe > somarDias(h.DiaDeAgora, 90) {
		quebradas = append(quebradas, "até 90 dias")
	}
	return quebradas
}

// conferirNoBanco grava sem passar pela aplicação, com qualquer tipo de limite na faixa, e desfaz: o banco só
// aceita o que cumpre as regras, e recusa pelos CHECKs.
func conferirNoBanco(t *testing.T, direto *sql.DB, h horarioSorteado) {
	t.Helper()
	limites := umDe(t, "[)", "[)", "[)", "[)", "[]", "(]", "()")
	tx, err := direto.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(t.Context(),
		"INSERT INTO reservas (sala, pessoa, periodo) VALUES ('azul', 'ana', tstzrange($1::timestamptz, $2::timestamptz, $3))",
		comFuso(h.inicio()), comFuso(h.fim()), limites)

	caso := fmt.Sprintf("%+v com limites %s direto no banco", h, limites)
	if len(h.regrasDoBanco()) == 0 && limites == "[)" {
		if err != nil {
			t.Fatalf("%s: cumpre as regras e deu %v", caso, err)
		}
		return
	}
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		t.Fatalf("%s: entrou (erro %v)", caso, err)
	}
	// 22000: a própria faixa recusa o fim antes do início, e nenhum CHECK chega a rodar.
	aoContrario := pg.Code == "22000" && h.duracao() < 0
	if !aoContrario && (pg.Code != "23514" || !slices.Contains(h.checksQuebrados(limites), pg.ConstraintName)) {
		t.Fatalf("%s: recusado por %s %s, esperava um CHECK destes: %q", caso, pg.Code, pg.ConstraintName, h.checksQuebrados(limites))
	}
}

func (h horarioSorteado) checksQuebrados(limites string) []string {
	var checks []string
	for _, regra := range h.regrasDoBanco() {
		switch regra {
		case "múltiplos de 15 minutos":
			checks = append(checks, "reservas_grade")
		case "pelo menos 15 minutos", "no máximo 4 horas":
			checks = append(checks, "reservas_duracao")
		default:
			checks = append(checks, "reservas_horario")
		}
	}
	if limites != "[)" || h.duracao() == 0 {
		checks = append(checks, "reservas_periodo_meio_aberto")
	}
	return checks
}
