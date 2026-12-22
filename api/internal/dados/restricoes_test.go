package dados_test

import (
	"bytes"
	"database/sql"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"app/internal/dados"
	"app/internal/dados/bancoteste"
)

func TestOBancoRecusaPeriodoSemInicioOuSemFim(t *testing.T) {
	endereco := bancoteste.Endereco(t)
	bancoteste.Abrir(t, endereco)
	direto, err := sql.Open("pgx", endereco)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = direto.Close() })
	casos := map[string][2]any{
		"sem fim":    {"2027-03-10 09:00:00-05", nil},
		"sem início": {nil, "2027-03-10 10:00:00-05"},
	}
	for nome, limites := range casos {
		t.Run(nome, func(t *testing.T) {
			_, err := direto.ExecContext(t.Context(),
				"INSERT INTO reservas (sala, pessoa, periodo) VALUES ('azul', 'ana', tstzrange($1::timestamptz, $2::timestamptz, '[)'))",
				limites[0], limites[1])

			if err == nil || !strings.Contains(err.Error(), "23514") {
				t.Fatalf("esperava recusa por CHECK (23514), veio %v", err)
			}
		})
	}
}

type logSeguro struct {
	sync.Mutex
	bytes.Buffer
}

func (l *logSeguro) Write(p []byte) (int, error) {
	l.Lock()
	defer l.Unlock()
	return l.Buffer.Write(p)
}

func (l *logSeguro) texto() string {
	l.Lock()
	defer l.Unlock()
	return l.String()
}

func capturarLog(t *testing.T) *logSeguro {
	t.Helper()
	log := &logSeguro{}
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return log
}

func TestMigracaoQueFalhaNaoLevaSQLAoLog(t *testing.T) {
	log := capturarLog(t)
	pasta := fstest.MapFS{"00001_quebra.sql": {Data: []byte("-- +goose Up\nSELECT * FROM nao_existe;\n")}}
	banco, err := dados.Abrir(t.Context(), bancoteste.Endereco(t), pasta)
	if err != nil {
		t.Fatal(err)
	}

	for limite := time.Now().Add(3 * time.Second); !strings.Contains(log.texto(), "42P01") && time.Now().Before(limite); {
		time.Sleep(20 * time.Millisecond)
	}
	_ = banco.Close()

	if !strings.Contains(log.texto(), "42P01") {
		t.Fatalf("o log não diz o que falhou: %s", log.texto())
	}
	for _, proibido := range []string{"nao_existe", "SELECT", "relation"} {
		if strings.Contains(log.texto(), proibido) {
			t.Fatalf("o log traz %q: %s", proibido, log.texto())
		}
	}
}
