package dados_test

import (
	"io"
	"net"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"app/internal/dados"
	"app/internal/dados/bancoteste"
)

func TestRecusaEnderecoInvalido(t *testing.T) {
	if _, err := dados.Abrir(t.Context(), "endereço errado", dados.Migracoes()); err == nil {
		t.Fatal("esperava erro")
	}
}

// A tentativa travada consome o prazo de 2 s; com o ticker de 1 s a próxima sai logo em seguida,
// e não 1 s depois do fim dela.
func TestBancoTravadoQueVoltaFicaProntoEmMenosDe3s(t *testing.T) {
	endereco, err := url.Parse(bancoteste.Endereco(t))
	if err != nil {
		t.Fatal(err)
	}
	destino := endereco.Host
	if endereco.Port() == "" {
		destino += ":5432"
	}
	var encaminha atomic.Bool
	porta := travadoAteLiberar(t, destino, &encaminha)
	pelaPorta := *endereco
	pelaPorta.Host = porta
	comeco := time.Now()

	banco, err := dados.Abrir(t.Context(), pelaPorta.String(), dados.Migracoes())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Close() })
	time.Sleep(10 * time.Millisecond)
	encaminha.Store(true)
	for !banco.Pronto() && time.Since(comeco) < 5*time.Second {
		time.Sleep(10 * time.Millisecond)
	}

	if demorou := time.Since(comeco); demorou >= 3*time.Second {
		t.Fatalf("ficou pronto em %s", demorou)
	}
}

func TestCloseEncerraAMigracaoNaHora(t *testing.T) {
	var nunca atomic.Bool
	banco, err := dados.Abrir(t.Context(), "postgres://ninguem@"+travadoAteLiberar(t, "", &nunca)+"/nada", dados.Migracoes())
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	comeco := time.Now()

	_ = banco.Close()

	if demorou := time.Since(comeco); demorou >= 500*time.Millisecond {
		t.Fatalf("Close levou %s", demorou)
	}
}

// travadoAteLiberar aceita conexões e não responde enquanto encaminha for falso; as que chegam depois
// vão ao destino.
func travadoAteLiberar(t *testing.T, destino string, encaminha *atomic.Bool) string {
	t.Helper()
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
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
			t.Cleanup(func() { _ = entrada.Close() })
			if !encaminha.Load() {
				continue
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
	return l.Addr().String()
}
