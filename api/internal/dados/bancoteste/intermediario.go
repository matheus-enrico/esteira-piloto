package bancoteste

import (
	"bytes"
	"io"
	"net"
	"net/url"
	"sync"
	"testing"
)

// Modo diz o que o Intermediario faz com as conexões.
type Modo int

const (
	// Encaminha repassa tudo ao banco.
	Encaminha Modo = iota
	// Recusa derruba cada conexão assim que chega.
	Recusa
	// NaoResponde aceita a conexão e nunca responde: um banco travado.
	NaoResponde
)

// Intermediario fica entre a aplicação e o banco do teste, para simular o banco caindo, travando ou
// cortando a conexão no meio.
type Intermediario struct {
	t        *testing.T
	destino  string
	endereco string

	mu      sync.Mutex
	modo    Modo
	corta   func(enviado []byte) bool // diz se é nesta mensagem que a conexão cai; nil não corta
	abertas map[net.Conn]struct{}
}

// NovoIntermediario cria um banco vazio para o teste e um intermediário na frente dele, já no modo dado.
func NovoIntermediario(t *testing.T, modo Modo) *Intermediario {
	t.Helper()
	banco, err := url.Parse(Endereco(t))
	if err != nil {
		t.Fatal(err)
	}
	destino := banco.Host
	if banco.Port() == "" {
		destino += ":5432"
	}
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	pelaPorta := *banco
	pelaPorta.Host = l.Addr().String()
	i := &Intermediario{t: t, destino: destino, endereco: pelaPorta.String(), modo: modo, abertas: map[net.Conn]struct{}{}}
	t.Cleanup(func() { _ = l.Close(); i.derrubar() })
	go i.aceitar(l)
	return i
}

// Direto é o endereço do banco sem o intermediário, para o teste conferir o que ficou gravado.
func (i *Intermediario) Direto() string {
	partes, _ := url.Parse(i.endereco)
	partes.Host = i.destino
	return partes.String()
}

// Endereco é o endereço do banco passando pelo intermediário, para entregar a dados.Abrir.
func (i *Intermediario) Endereco() string { return i.endereco }

// Mudar troca o modo. Em NaoResponde as conexões abertas continuam abertas, mas o que a aplicação manda
// não chega mais ao banco, como um banco travado. Nos outros, elas caem: as que ficaram mudas perderam o
// passo da conversa.
func (i *Intermediario) Mudar(modo Modo) {
	i.mu.Lock()
	i.modo, i.corta = modo, nil
	i.mu.Unlock()
	if modo != NaoResponde {
		i.derrubar()
	}
}

// CortaAoVer encaminha até a aplicação mandar um texto que contenha texto: entrega esses bytes ao banco e
// fecha a conexão dos dois lados. Só corta uma vez; depois volta a encaminhar.
func (i *Intermediario) CortaAoVer(texto string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.modo, i.corta = Encaminha, func(enviado []byte) bool { return bytes.Contains(enviado, []byte(texto)) }
}

// CortaNaMensagem é como CortaAoVer, mas corta na n-ésima mensagem que a aplicação mandar a partir de agora,
// seja qual for: abrir a conexão, preparar, consultar ou o commit.
func (i *Intermediario) CortaNaMensagem(n int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.modo, i.corta = Encaminha, func([]byte) bool { n--; return n == 0 }
}

// Cortou diz se o corte pedido já aconteceu e desarma o que não aconteceu.
func (i *Intermediario) Cortou() bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	cortou := i.corta == nil
	i.corta = nil
	return cortou
}

func (i *Intermediario) derrubar() {
	i.mu.Lock()
	defer i.mu.Unlock()
	for c := range i.abertas {
		_ = c.Close()
		delete(i.abertas, c)
	}
}

func (i *Intermediario) guardar(c net.Conn) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.abertas[c] = struct{}{}
}

func (i *Intermediario) aceitar(l net.Listener) {
	for {
		entrada, err := l.Accept()
		if err != nil {
			return
		}
		i.mu.Lock()
		modo := i.modo
		i.mu.Unlock()
		switch modo {
		case Recusa:
			if tcp, ok := entrada.(*net.TCPConn); ok {
				_ = tcp.SetLinger(0) // fecha com RST, como uma porta recusada no meio
			}
			_ = entrada.Close()
		case NaoResponde:
			i.guardar(entrada)
		case Encaminha:
			go i.encaminhar(entrada)
		}
	}
}

func (i *Intermediario) encaminhar(entrada net.Conn) {
	saida, err := new(net.Dialer).DialContext(i.t.Context(), "tcp", i.destino)
	if err != nil {
		_ = entrada.Close()
		return
	}
	i.guardar(entrada)
	i.guardar(saida)
	go func() { _, _ = io.Copy(entrada, saida); _ = entrada.Close() }()
	buf := make([]byte, 32*1024)
	for {
		n, err := entrada.Read(buf)
		if n > 0 && !i.entregar(entrada, saida, buf[:n]) {
			break
		}
		if err != nil {
			break
		}
	}
	_ = saida.Close()
}

// entregar passa ao banco o que a aplicação mandou e diz se a conexão continua.
func (i *Intermediario) entregar(entrada, saida net.Conn, enviado []byte) bool {
	if i.mudo() {
		return true
	}
	corta := i.deveCortar(enviado)
	if corta {
		// A volta fecha antes da entrega, para a resposta do banco não escapar. O banco ainda recebe o comando
		// inteiro: um COMMIT entregue é gravado, e a aplicação fica sem a resposta.
		_ = entrada.Close()
	}
	_, err := saida.Write(enviado)
	return err == nil && !corta
}

func (i *Intermediario) mudo() bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.modo == NaoResponde
}

func (i *Intermediario) deveCortar(enviado []byte) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.corta == nil || !i.corta(enviado) {
		return false
	}
	i.corta = nil
	return true
}
