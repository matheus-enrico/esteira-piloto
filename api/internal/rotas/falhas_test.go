package rotas_test

import (
	"bytes"
	"database/sql"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"app/internal/dados/bancoteste"
)

func TestErroNaoPrevistoDoBancoDa500SemSQLNemPessoaNoCorpoENoLog(t *testing.T) {
	endereco := bancoteste.Endereco(t)
	app := aplicacao(t, bancoteste.Abrir(t, endereco), agoraPadrao)
	direto, err := sql.Open("pgx", endereco)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = direto.Close() })
	// Uma restrição que a aplicação não conhece faz o banco responder um SQLSTATE não previsto (23514).
	if _, err := direto.ExecContext(t.Context(), "ALTER TABLE reservas ADD CONSTRAINT sem_verde CHECK (sala <> 'verde')"); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	codigo, corpo := pedir(t, app, http.MethodPost, "/reservas",
		`{"sala":"verde","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`, map[string]string{"X-Pessoa": "ana-segredo"})

	if codigo != http.StatusInternalServerError || corpo != `{"erro":"erro interno"}` {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
	if !strings.Contains(log.String(), "23514") {
		t.Fatalf("o log não diz o que falhou: %s", log.String())
	}
	for _, proibido := range []string{"INSERT", "Failing row", "ana-segredo"} {
		if strings.Contains(log.String(), proibido) {
			t.Fatalf("o log traz %q: %s", proibido, log.String())
		}
	}
}

func TestBancoSemResponderDa503(t *testing.T) {
	banco := bancoteste.Novo(t)
	app := aplicacao(t, banco, agoraPadrao)
	_ = banco.Close()

	codigo, corpo := pedir(t, app, http.MethodPost, "/reservas",
		`{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`, map[string]string{"X-Pessoa": "ana"})

	if codigo != http.StatusServiceUnavailable || corpo != `{"erro":"serviço indisponível, tente de novo"}` {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
}

func TestRecusaCorpoInvalidoOuGrande(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	prefixo := `{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"`
	sufixo := `}`
	casos := []struct {
		nome, corpo string
		codigo      int
	}{
		{"vazio", "", http.StatusBadRequest},
		{"não é JSON", "sala=azul", http.StatusBadRequest},
		{"exatamente 4 KB", prefixo + strings.Repeat(" ", 4096-len(prefixo)-len(sufixo)) + sufixo, http.StatusCreated},
		{"um byte acima de 4 KB", `{"sala":"verde","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"` + strings.Repeat(" ", 4097-len(prefixo)-1-len(sufixo)) + sufixo, http.StatusRequestEntityTooLarge},
		{"acima de 4 KB", `{"sala":"` + strings.Repeat("a", 5000) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, corpo := pedir(t, app, http.MethodPost, "/reservas", c.corpo, map[string]string{"X-Pessoa": "ana"})

			if codigo != c.codigo {
				t.Fatalf("veio %d %s, esperava %d", codigo, corpo, c.codigo)
			}
			if codigo >= 400 && !strings.HasPrefix(corpo, `{"erro":`) {
				t.Fatalf("erro fora de JSON: %d %s", codigo, corpo)
			}
		})
	}
}
