package rotas_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"app/internal/dados"
	"app/internal/dados/bancoteste"
)

const (
	indisponivel  = `{"erro":"serviço indisponível, tente de novo"}`
	pedidoAzul    = `{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`
	pessoaVigiada = "ana-segredo"
)

// abrirPor abre o banco do jeito da aplicação, sem esperar as migrações.
func abrirPor(t *testing.T, endereco string, migracoes fs.FS) *dados.Banco {
	t.Helper()
	banco, err := dados.Abrir(t.Context(), endereco, migracoes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	return banco
}

// gravarLog troca o log da aplicação por um que o teste lê.
func gravarLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return &log
}

// semSQLNemPessoa confere que nem o texto nem o log mostram SQL ou o X-Pessoa.
func semSQLNemPessoa(t *testing.T, corpo, log string) {
	t.Helper()
	for _, proibido := range []string{"INSERT", "SELECT", "pg_advisory", "goose", pessoaVigiada} {
		if strings.Contains(corpo, proibido) || strings.Contains(log, proibido) {
			t.Fatalf("aparece %q.\ncorpo: %s\nlog: %s", proibido, corpo, log)
		}
	}
}

// reservarAte repete o pedido até vir 201 ou passar o prazo, e devolve quanto levou.
func reservarAte(t *testing.T, app http.Handler, prazo time.Duration, pedido string, cabecalhos map[string]string) (int, string, time.Duration) {
	t.Helper()
	comeco := time.Now()
	for {
		codigo, corpo := pedir(t, app, http.MethodPost, "/reservas", pedido, cabecalhos)
		if codigo == http.StatusCreated || time.Since(comeco) > prazo {
			return codigo, corpo, time.Since(comeco)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestSobeComOBancoRecusandoEResponde503EmPortugues(t *testing.T) {
	log := gravarLog(t)
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.Recusa)
	app := aplicacao(t, abrirPor(t, intermediario.Endereco(), dados.Migracoes()), agoraPadrao)
	time.Sleep(1200 * time.Millisecond) // a migração tenta e falha mais de uma vez

	codigo, corpo := pedir(t, app, http.MethodPost, "/reservas", pedidoAzul, map[string]string{"X-Pessoa": pessoaVigiada})

	if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
	semSQLNemPessoa(t, corpo, log.String())
}

func TestBancoQueNaoRespondeDa503EmMenosDe3sEVoltaSozinhoEm3s(t *testing.T) {
	log := gravarLog(t)
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.Encaminha)
	banco := bancoteste.Abrir(t, intermediario.Endereco())
	app := aplicacao(t, banco, agoraPadrao)
	pessoa := map[string]string{"X-Pessoa": pessoaVigiada}
	if codigo, corpo := pedir(t, app, http.MethodPost, "/reservas", pedidoAzul, pessoa); codigo != http.StatusCreated {
		t.Fatalf("com o banco no ar veio %d %s", codigo, corpo)
	}
	intermediario.Mudar(bancoteste.NaoResponde)
	comeco := time.Now()

	codigo, corpo := pedir(t, app, http.MethodPost, "/reservas",
		`{"sala":"verde","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`, pessoa)

	if demorou := time.Since(comeco); demorou >= 3*time.Second || codigo != http.StatusServiceUnavailable || corpo != indisponivel {
		t.Fatalf("banco travado: veio %d %s em %s", codigo, corpo, demorou)
	}
	intermediario.Mudar(bancoteste.Encaminha)
	codigo, corpo, demorou := reservarAte(t, app, 3*time.Second,
		`{"sala":"azul","inicio":"2027-03-10T11:00","fim":"2027-03-10T12:00"}`, map[string]string{"X-Pessoa": "bia"})
	if codigo != http.StatusCreated || demorou > 3*time.Second {
		t.Fatalf("o banco voltou e veio %d %s em %s", codigo, corpo, demorou)
	}
	semSQLNemPessoa(t, "", log.String())
}

func TestSobeComOBancoTravadoEPassaAReservarQuandoEleVolta(t *testing.T) {
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.NaoResponde)
	app := aplicacao(t, abrirPor(t, intermediario.Endereco(), dados.Migracoes()), agoraPadrao)
	comeco := time.Now()

	codigo, corpo := pedir(t, app, http.MethodPost, "/reservas", pedidoAzul, map[string]string{"X-Pessoa": "ana"})

	if demorou := time.Since(comeco); demorou >= 3*time.Second || codigo != http.StatusServiceUnavailable {
		t.Fatalf("veio %d %s em %s", codigo, corpo, demorou)
	}
	// A primeira tentativa de migrar cai aqui: quem volta é a seguinte, sozinha.
	intermediario.Mudar(bancoteste.Recusa)
	time.Sleep(200 * time.Millisecond)
	intermediario.Mudar(bancoteste.Encaminha)
	if codigo, corpo, demorou := reservarAte(t, app, 3*time.Second, pedidoAzul, map[string]string{"X-Pessoa": "ana"}); codigo != http.StatusCreated {
		t.Fatalf("o banco voltou e veio %d %s em %s", codigo, corpo, demorou)
	}
}

func TestComBancoNoArAntesDaMigracaoTerminarDa503EDepois201(t *testing.T) {
	t.Parallel()
	endereco := bancoteste.Endereco(t)
	direto := conectar(t, endereco)
	if _, err := direto.ExecContext(t.Context(), "CREATE TABLE liberado (id INT)"); err != nil {
		t.Fatal(err)
	}
	app := aplicacao(t, abrirPor(t, endereco, bancoteste.MigracoesComTrava(t)), agoraPadrao)
	time.Sleep(1200 * time.Millisecond) // as tabelas já existem, só a última migração falta

	codigo, corpo := pedir(t, app, http.MethodPost, "/reservas", pedidoAzul, map[string]string{"X-Pessoa": "ana"})
	if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
		t.Fatalf("antes de migrar veio %d %s", codigo, corpo)
	}
	codigo, corpo = pedir(t, app, http.MethodGet, "/saude", "", nil)
	if codigo != http.StatusServiceUnavailable || corpo != `{"erro":"serviço iniciando, tente de novo","situacao":"iniciando"}` {
		t.Fatalf("/saude antes de migrar veio %d %s", codigo, corpo)
	}

	if _, err := direto.ExecContext(t.Context(), "INSERT INTO liberado VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	if codigo, corpo, demorou := reservarAte(t, app, 3*time.Second, pedidoAzul, map[string]string{"X-Pessoa": "ana"}); codigo != http.StatusCreated {
		t.Fatalf("depois de liberar veio %d %s em %s", codigo, corpo, demorou)
	}
	if codigo, corpo := pedir(t, app, http.MethodGet, "/saude", "", nil); codigo != http.StatusOK {
		t.Fatalf("/saude depois de migrar veio %d %s", codigo, corpo)
	}
}

func TestConexaoCortadaNoInsertDa503(t *testing.T) {
	log := gravarLog(t)
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.Encaminha)
	app := aplicacao(t, bancoteste.Abrir(t, intermediario.Endereco()), agoraPadrao)
	intermediario.CortaAoVer("INSERT INTO reservas")

	codigo, corpo := pedir(t, app, http.MethodPost, "/reservas", pedidoAzul, map[string]string{"X-Pessoa": pessoaVigiada})

	if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
	if n := contarReservas(t, intermediario.Direto()); n != 0 {
		t.Fatalf("ficaram %d reservas", n)
	}
	semSQLNemPessoa(t, corpo, log.String())
}

func TestConexaoCortadaNoCommitDa503EORetryComAMesmaChaveDevolveAReservaGravada(t *testing.T) {
	log := gravarLog(t)
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.Encaminha)
	app := aplicacao(t, bancoteste.Abrir(t, intermediario.Endereco()), agoraPadrao)
	cabecalhos := map[string]string{"X-Pessoa": pessoaVigiada, "Chave-Pedido": "k1"}
	intermediario.CortaAoVer("commit")

	codigo, corpo := pedir(t, app, http.MethodPost, "/reservas", pedidoAzul, cabecalhos)
	if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
		t.Fatalf("no corte veio %d %s", codigo, corpo)
	}
	semSQLNemPessoa(t, corpo, log.String())

	codigo, corpo = pedir(t, app, http.MethodPost, "/reservas", pedidoAzul, cabecalhos)
	if codigo != http.StatusCreated {
		t.Fatalf("o retry veio %d %s", codigo, corpo)
	}
	var reserva struct{ ID string }
	if err := json.Unmarshal([]byte(corpo), &reserva); err != nil {
		t.Fatal(err)
	}
	direto := conectar(t, intermediario.Direto())
	var n int
	var id string
	if err := direto.QueryRowContext(t.Context(), "SELECT count(*), min(id::text) FROM reservas").Scan(&n, &id); err != nil {
		t.Fatal(err)
	}
	if n != 1 || id != reserva.ID {
		t.Fatalf("%d reservas gravadas, a primeira %s; o retry devolveu %s", n, id, reserva.ID)
	}
}

func conectar(t *testing.T, endereco string) *sql.DB {
	t.Helper()
	direto, err := sql.Open("pgx", endereco)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = direto.Close() })
	return direto
}

func contarReservas(t *testing.T, endereco string) int {
	t.Helper()
	var n int
	if err := conectar(t, endereco).QueryRowContext(t.Context(), "SELECT count(*) FROM reservas").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
