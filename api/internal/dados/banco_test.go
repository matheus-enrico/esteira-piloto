package dados_test

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"app/internal/dados"
	"app/internal/dados/bancoteste"
	"app/internal/negocio"
)

func TestRecusaSubirSemMigracoes(t *testing.T) {
	if _, err := dados.Abrir(t.Context(), "postgres://ninguem@127.0.0.1:1/nada", fstest.MapFS{}); err == nil {
		t.Fatal("esperava erro")
	}
}

func TestSobeSemBancoDevolveIndisponivelEFicaProntoQuandoOBancoAparece(t *testing.T) {
	endereco, err := url.Parse(bancoteste.Endereco(t))
	if err != nil {
		t.Fatal(err)
	}
	destino := endereco.Host
	if endereco.Port() == "" {
		destino += ":5432"
	}
	porta := portaLivre(t)
	semBanco := *endereco
	semBanco.Host = porta

	banco, err := dados.Abrir(t.Context(), semBanco.String(), dados.Migracoes())
	if err != nil {
		t.Fatalf("Abrir não pode esperar o banco: %v", err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	time.Sleep(1500 * time.Millisecond) // deixa a migração falhar mais de uma vez

	if err := banco.NaTravaDaPessoa(t.Context(), "ana", nadaFazer); !errors.Is(err, negocio.ErrIndisponivel) {
		t.Fatalf("sem banco veio %v", err)
	}

	encaminhar(t, porta, destino)
	limite := time.Now().Add(3 * time.Second)
	for !banco.Pronto() && time.Now().Before(limite) {
		time.Sleep(20 * time.Millisecond)
	}

	if err := banco.NaTravaDaPessoa(t.Context(), "ana", inserir("ana")); err != nil {
		t.Fatalf("o banco apareceu e ainda veio %v", err)
	}
}

func TestOPoolNaoPassaDeVinteConexoes(t *testing.T) {
	if maximo := bancoteste.Novo(t).Stats().MaxOpenConnections; maximo != 20 {
		t.Fatalf("máximo de %d conexões", maximo)
	}
}

func TestErroNaoPrevistoDoBancoNaoLevaSQLNemAPessoa(t *testing.T) {
	banco := bancoteste.Novo(t)

	err := banco.NaTravaDaPessoa(t.Context(), "ana", inserir("ANA-SEGREDO"))

	if !errors.Is(err, negocio.ErrInterno) {
		t.Fatalf("veio %v", err)
	}
	for _, proibido := range []string{"INSERT", "Failing row", "ANA-SEGREDO"} {
		if strings.Contains(err.Error(), proibido) {
			t.Fatalf("o erro %q traz %q", err, proibido)
		}
	}
}

func TestRecusaConsultarComBancoNoArAntesDaMigracaoTerminar(t *testing.T) {
	endereco := bancoteste.Endereco(t)
	direto, err := sql.Open("pgx", endereco)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = direto.Close() })
	if _, err := direto.ExecContext(t.Context(), "CREATE TABLE liberado (id INT)"); err != nil {
		t.Fatal(err)
	}
	banco, err := dados.Abrir(t.Context(), endereco, bancoteste.MigracoesComTrava(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	time.Sleep(150 * time.Millisecond)

	if banco.Pronto() {
		t.Fatal("não podia estar pronto antes da migração passar")
	}
	if err := banco.NaTravaDaPessoa(t.Context(), "ana", inserir("ana")); !errors.Is(err, negocio.ErrIndisponivel) {
		t.Fatalf("sem migração terminada veio %v, esperava ErrIndisponivel", err)
	}

	if _, err := direto.ExecContext(t.Context(), "INSERT INTO liberado VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	for limite := time.Now().Add(3 * time.Second); !banco.Pronto(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(limite) {
			t.Fatal("não ficou pronto em 3 s depois de liberar a migração")
		}
	}
	if err := banco.NaTravaDaPessoa(t.Context(), "ana", inserir("ana")); err != nil {
		t.Fatalf("depois de migrar veio %v", err)
	}
}

func TestAplicaAsMigracoes(t *testing.T) {
	banco, err := sql.Open("pgx", bancoteste.Endereco(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	pasta := fstest.MapFS{"99999_cria.sql": {Data: []byte("-- +goose Up\nCREATE TABLE criada (id INT);\n")}}

	if err := dados.Migrar(t.Context(), banco, pasta); err != nil {
		t.Fatal(err)
	}
	if _, err := banco.ExecContext(t.Context(), "INSERT INTO criada VALUES (1)"); err != nil {
		t.Fatal(err)
	}
}

func nadaFazer(negocio.Transacao) error { return nil }

func inserir(pessoa string) func(negocio.Transacao) error {
	return func(tx negocio.Transacao) error {
		inicio := time.Date(2027, 3, 10, 9, 0, 0, 0, negocio.Fuso)
		_, err := tx.Inserir(context.Background(), negocio.Reserva{Sala: "azul", Pessoa: pessoa, Inicio: inicio, Fim: inicio.Add(time.Hour)})
		return err
	}
}

// portaLivre devolve um endereço em que ninguém escuta: conectar nele é recusado.
func portaLivre(t *testing.T) string {
	t.Helper()
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	endereco := l.Addr().String()
	_ = l.Close()
	return endereco
}

// encaminhar passa a escutar em porta e repassar cada conexão ao banco de verdade.
func encaminhar(t *testing.T, porta, destino string) {
	t.Helper()
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", porta)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			entrada, err := l.Accept()
			if err != nil {
				return
			}
			saida, err := new(net.Dialer).DialContext(t.Context(), "tcp", destino)
			if err != nil {
				_ = entrada.Close()
				continue
			}
			go func() { _, _ = io.Copy(saida, entrada); _ = saida.Close() }()
			go func() { _, _ = io.Copy(entrada, saida); _ = entrada.Close() }()
		}
	}()
}

func TestMigrarQueFalhaNaoDevolveOSQL(t *testing.T) {
	banco, err := sql.Open("pgx", bancoteste.Endereco(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	pasta := fstest.MapFS{"99999_quebra.sql": {Data: []byte("-- +goose Up\nSELECT segredo_da_coluna FROM tabela_que_nao_existe;\n")}}

	err = dados.Migrar(t.Context(), banco, pasta)

	if !errors.Is(err, negocio.ErrInterno) {
		t.Fatalf("veio %v, esperava ErrInterno", err)
	}
	for _, proibido := range []string{"SELECT", "segredo_da_coluna", "tabela_que_nao_existe", "99999_quebra"} {
		if strings.Contains(err.Error(), proibido) {
			t.Fatalf("o erro %q traz %q", err, proibido)
		}
	}
}

func TestMigrarComArquivosQueNaoSeLeemNaoDevolveONomeNemOGoose(t *testing.T) {
	banco, err := sql.Open("pgx", bancoteste.Endereco(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	// Duas migrações com a mesma versão: o goose recusa ler a pasta e cita os dois arquivos.
	pasta := fstest.MapFS{
		"00007_segredo_um.sql":   {Data: []byte("-- +goose Up\nSELECT 1;\n")},
		"00007_segredo_dois.sql": {Data: []byte("-- +goose Up\nSELECT 2;\n")},
	}

	err = dados.Migrar(t.Context(), banco, pasta)

	if err == nil {
		t.Fatal("esperava erro")
	}
	for _, proibido := range []string{"segredo", "00007", "goose", "SELECT"} {
		if strings.Contains(err.Error(), proibido) {
			t.Fatalf("o erro %q traz %q", err, proibido)
		}
	}
}

func TestMigrarComBancoForaDoArDevolveIndisponivelSemOEndereco(t *testing.T) {
	banco, err := sql.Open("pgx", "postgres://ninguem:senha-secreta@127.0.0.1:1/nada?connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	pasta := fstest.MapFS{"00001_um.sql": {Data: []byte("-- +goose Up\nSELECT 1;\n")}}

	err = dados.Migrar(t.Context(), banco, pasta)

	if !errors.Is(err, negocio.ErrIndisponivel) {
		t.Fatalf("veio %v, esperava ErrIndisponivel", err)
	}
	for _, proibido := range []string{"senha-secreta", "127.0.0.1", "goose", "00001"} {
		if strings.Contains(err.Error(), proibido) {
			t.Fatalf("o erro %q traz %q", err, proibido)
		}
	}
}
