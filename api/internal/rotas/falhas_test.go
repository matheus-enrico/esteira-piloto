package rotas_test

import (
	"bytes"
	"database/sql"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"app/internal/dados"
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
		{"vazio", "", http.StatusUnprocessableEntity},
		{"não é JSON", "sala=azul", http.StatusUnprocessableEntity},
		{"tipo errado", `{"sala":1,"inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`, http.StatusUnprocessableEntity},
		{"dois JSONs colados", prefixo + sufixo + prefixo + sufixo, http.StatusUnprocessableEntity},
		{"lixo depois do objeto", prefixo + sufixo + "x", http.StatusUnprocessableEntity},
		{"JSON válido seguido de 5000 espaços", prefixo + sufixo + strings.Repeat(" ", 5000), http.StatusRequestEntityTooLarge},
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

func TestSemPessoaDa401AntesDeOlharOCorpo(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for nome, corpo := range map[string]string{"inválido": "sala=azul", "acima de 4 KB": strings.Repeat(" ", 5000)} {
		t.Run(nome, func(t *testing.T) {
			codigo, texto := pedir(t, app, http.MethodPost, "/reservas", corpo, nil)

			if codigo != http.StatusUnauthorized || !strings.HasPrefix(texto, `{"erro":`) {
				t.Fatalf("veio %d %s", codigo, texto)
			}
		})
	}
}

func TestSaudeComBancoQueNaoRespondeDa503EmMenosDe3sSemErroCruNoLog(t *testing.T) {
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	banco, err := dados.Abrir(t.Context(), "postgres://ninguem@"+mudo(t)+"/nada?sslmode=disable", dados.Migracoes())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	app := aplicacao(t, banco, agoraPadrao)
	comeco := time.Now()

	type resultado struct {
		codigo int
		corpo  string
	}
	veio := make(chan resultado, 1)
	go func() {
		resposta := httptest.NewRecorder()
		app.ServeHTTP(resposta, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/saude", nil))
		veio <- resultado{resposta.Code, resposta.Body.String()}
	}()
	var codigo int
	var corpo string
	select {
	case r := <-veio:
		codigo, corpo = r.codigo, r.corpo
	case <-time.After(5 * time.Second):
		t.Fatal("/saude não respondeu em 5 s")
	}

	if demorou := time.Since(comeco); demorou >= 3*time.Second || codigo != http.StatusServiceUnavailable {
		t.Fatalf("veio %d %s em %s", codigo, corpo, demorou)
	}
	if strings.Contains(log.String(), "ninguem") || strings.Contains(log.String(), "context deadline") {
		t.Fatalf("o log traz o erro cru: %s", log.String())
	}
}

// mudo escuta e aceita conexões, mas nunca responde: um banco travado.
func mudo(t *testing.T) string {
	t.Helper()
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { _ = c.Close() })
		}
	}()
	return l.Addr().String()
}
