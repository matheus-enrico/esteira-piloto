package dados

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"syscall"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"app/internal/negocio"
)

func TestTraduzPelaPresencaDoSQLSTATE(t *testing.T) {
	casos := []struct {
		nome   string
		erro   error
		espera error
	}{
		{"fim da conexão", io.EOF, negocio.ErrIndisponivel},
		{"conexão cortada no meio", io.ErrUnexpectedEOF, negocio.ErrIndisponivel},
		{"conexão ruim", sqldriver.ErrBadConn, negocio.ErrIndisponivel},
		{"conexão já fechada", sql.ErrConnDone, negocio.ErrIndisponivel},
		{"recusada", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, negocio.ErrIndisponivel},
		{"reiniciada", &net.OpError{Op: "read", Err: syscall.ECONNRESET}, negocio.ErrIndisponivel},
		{"prazo", fmt.Errorf("consulta: %w", context.DeadlineExceeded), negocio.ErrIndisponivel},
		{"conexão caiu", &pgconn.PgError{Code: "08006"}, negocio.ErrIndisponivel},
		{"deadlock", &pgconn.PgError{Code: "40P01"}, negocio.ErrIndisponivel},
		{"serialização", &pgconn.PgError{Code: "40001"}, negocio.ErrIndisponivel},
		{"conexões demais", &pgconn.PgError{Code: "53300"}, negocio.ErrIndisponivel},
		{"banco subindo", &pgconn.PgError{Code: "57P03"}, negocio.ErrIndisponivel},
		{"sistema", &pgconn.PgError{Code: "58000"}, negocio.ErrIndisponivel},
		{"texto inválido", &pgconn.PgError{Code: "22021"}, negocio.ErrInterno},
		{"check", &pgconn.PgError{Code: "23514", ConstraintName: "reservas_duracao"}, negocio.ErrInterno},
		{"tabela não existe", &pgconn.PgError{Code: "42P01"}, negocio.ErrInterno},
		{"outra chave estrangeira", &pgconn.PgError{Code: "23503", ConstraintName: "outra"}, negocio.ErrInterno},
		{"sem linha, que devia ser tratado onde aconteceu", fmt.Errorf("buscar: %w", sql.ErrNoRows), negocio.ErrInterno},
		{"código vazio", &pgconn.PgError{Code: ""}, negocio.ErrInterno},
		{"código de um caractere", &pgconn.PgError{Code: "4"}, negocio.ErrInterno},
		{"sobreposição", &pgconn.PgError{Code: "23P01"}, negocio.ErrSobreposicao},
		{"sala não existe", &pgconn.PgError{Code: "23503", ConstraintName: "reservas_sala_fkey"}, negocio.ErrNaoEncontrada},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if veio := traduzir(c.erro); !errors.Is(veio, c.espera) {
				t.Fatalf("veio %v, esperava %v", veio, c.espera)
			}
		})
	}
}

func TestErroInternoGuardaSoCodigoERestricao(t *testing.T) {
	pg := &pgconn.PgError{Code: "23514", ConstraintName: "reservas_pessoa_formato",
		Message: "INSERT INTO reservas", Detail: "Failing row contains (ana-segredo)"}

	texto := traduzir(fmt.Errorf("inserir: %w", pg)).Error()

	if !strings.Contains(texto, "23514") || !strings.Contains(texto, "reservas_pessoa_formato") ||
		strings.Contains(texto, "INSERT") || strings.Contains(texto, "ana-segredo") {
		t.Fatalf("veio %q", texto)
	}
}

func TestNadaParaTraduzir(t *testing.T) {
	if traduzir(nil) != nil {
		t.Fatal("esperava nil")
	}
}

func TestIndisponibilidadeNaoLevaOTextoDoErroOriginal(t *testing.T) {
	original := fmt.Errorf(`failed to execute SQL query "SELECT * FROM nao_existe": %w`, io.ErrUnexpectedEOF)

	veio := traduzir(original)

	if !errors.Is(veio, negocio.ErrIndisponivel) || strings.Contains(veio.Error(), "SELECT") {
		t.Fatalf("veio %q", veio)
	}
}
