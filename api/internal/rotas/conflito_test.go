package rotas_test

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
)

func TestRecusaSobreposicaoNaMesmaSalaSemDizerQuemReservou(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	if codigo, r := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:30"); codigo != http.StatusCreated {
		t.Fatalf("primeira: %d %+v", codigo, r)
	}
	casos := []struct {
		nome, sala, inicio, fim string
		codigo                  int
	}{
		{"o mesmo horário", "azul", "2027-03-10T09:00", "2027-03-10T10:30", http.StatusConflict},
		{"meia hora em comum no fim", "azul", "2027-03-10T10:00", "2027-03-10T11:00", http.StatusConflict},
		{"meia hora em comum no início", "azul", "2027-03-10T08:30", "2027-03-10T09:30", http.StatusConflict},
		{"envolve a outra inteira", "azul", "2027-03-10T08:00", "2027-03-10T11:00", http.StatusConflict},
		{"dentro da outra", "azul", "2027-03-10T09:30", "2027-03-10T09:45", http.StatusConflict},
		{"começa quando a outra termina", "azul", "2027-03-10T10:30", "2027-03-10T11:00", http.StatusCreated},
		{"termina quando a outra começa", "azul", "2027-03-10T08:00", "2027-03-10T09:00", http.StatusCreated},
		{"mesmo horário em outra sala", "verde", "2027-03-10T09:00", "2027-03-10T10:30", http.StatusCreated},
	}
	for i, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, r := reservarComo(t, app, fmt.Sprintf("bia-%d", i), c.sala, c.inicio, c.fim)

			if codigo != c.codigo {
				t.Fatalf("veio %d %+v", codigo, r)
			}
			if codigo == http.StatusConflict && (r.Erro != "a sala já está reservada nesse horário" || strings.Contains(r.Erro, "ana")) {
				t.Fatalf("mensagem %q", r.Erro)
			}
		})
	}
}

func TestRecusaAQuartaReservaFuturaDaMesmaPessoaComOutraMensagem(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for dia := 10; dia <= 12; dia++ {
		dataDia := fmt.Sprintf("2027-03-%d", dia)
		if codigo, r := reservarComo(t, app, "ana", "azul", dataDia+"T09:00", dataDia+"T10:00"); codigo != http.StatusCreated {
			t.Fatalf("reserva %d: %d %+v", dia, codigo, r)
		}
	}

	codigo, r := reservarComo(t, app, "ana", "verde", "2027-03-13T09:00", "2027-03-13T10:00")

	if codigo != http.StatusConflict || r.Erro != "você já tem 3 reservas futuras, o máximo permitido" {
		t.Fatalf("veio %d %+v", codigo, r)
	}
	if codigo, r := reservarComo(t, app, "bia", "verde", "2027-03-13T09:00", "2027-03-13T10:00"); codigo != http.StatusCreated {
		t.Fatalf("outra pessoa: %d %+v", codigo, r)
	}
}

func TestReservaJaComecadaNaoContaNoLimite(t *testing.T) {
	banco := bancoteste.Novo(t)
	antes := aplicacao(t, banco, agoraPadrao)
	for dia := 2; dia <= 4; dia++ {
		dataDia := fmt.Sprintf("2027-03-0%d", dia)
		if codigo, r := reservarComo(t, antes, "ana", "azul", dataDia+"T09:00", dataDia+"T10:00"); codigo != http.StatusCreated {
			t.Fatalf("reserva %d: %d %+v", dia, codigo, r)
		}
	}
	// 2 de março, 09:00 em Nova York: a primeira começou.
	depois := aplicacao(t, banco, time.Date(2027, 3, 2, 14, 0, 0, 0, time.UTC))

	if codigo, r := reservarComo(t, depois, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00"); codigo != http.StatusCreated {
		t.Fatalf("veio %d %+v", codigo, r)
	}
}

type contagem struct {
	sync.Mutex
	codigos map[int]int
}

// disparar manda todos os pedidos juntos ao servidor de verdade e conta os códigos.
func disparar(t *testing.T, servidor *httptest.Server, pedidos []func() (*http.Request, error)) map[int]int {
	t.Helper()
	c := contagem{codigos: map[int]int{}}
	var largada, fim sync.WaitGroup
	largada.Add(1)
	for _, montar := range pedidos {
		fim.Go(func() {
			pedido, err := montar()
			if err != nil {
				t.Error(err)
				return
			}
			largada.Wait()
			resposta, err := servidor.Client().Do(pedido)
			if err != nil {
				t.Error(err)
				return
			}
			_ = resposta.Body.Close()
			c.Lock()
			c.codigos[resposta.StatusCode]++
			c.Unlock()
		})
	}
	largada.Done()
	fim.Wait()
	return c.codigos
}

func pedidoReserva(t *testing.T, servidor *httptest.Server, pessoa, inicio, fim string) func() (*http.Request, error) {
	return func() (*http.Request, error) {
		corpo := `{"sala":"azul","inicio":"` + inicio + `","fim":"` + fim + `"}`
		pedido, err := http.NewRequestWithContext(t.Context(), http.MethodPost, servidor.URL+"/reservas", strings.NewReader(corpo))
		if err == nil {
			pedido.Header.Set("X-Pessoa", pessoa)
		}
		return pedido, err
	}
}

func servidorDeTeste(t *testing.T) *httptest.Server {
	t.Helper()
	servidor := httptest.NewServer(aplicacao(t, bancoteste.Novo(t), agoraPadrao))
	t.Cleanup(servidor.Close)
	servidor.Client().Transport.(*http.Transport).MaxIdleConnsPerHost = 100
	return servidor
}

func TestCemPedidosSimultaneosParaOMesmoHorarioDaoUm201ENoventaENove409(t *testing.T) {
	servidor := servidorDeTeste(t)
	var pedidos []func() (*http.Request, error)
	for i := range 100 {
		pedidos = append(pedidos, pedidoReserva(t, servidor, fmt.Sprintf("p-%d", i), "2027-03-10T09:00", "2027-03-10T10:00"))
	}

	codigos := disparar(t, servidor, pedidos)

	if codigos[http.StatusCreated] != 1 || codigos[http.StatusConflict] != 99 {
		t.Fatalf("veio %v", codigos)
	}
}

func TestDezPedidosSimultaneosDaMesmaPessoaDaoExatamenteTres201(t *testing.T) {
	servidor := servidorDeTeste(t)
	var pedidos []func() (*http.Request, error)
	for i := range 10 {
		dataDia := fmt.Sprintf("2027-03-%d", 10+i)
		pedidos = append(pedidos, pedidoReserva(t, servidor, "ana", dataDia+"T09:00", dataDia+"T10:00"))
	}

	codigos := disparar(t, servidor, pedidos)

	if codigos[http.StatusCreated] != 3 || codigos[http.StatusConflict] != 7 {
		t.Fatalf("veio %v", codigos)
	}
}

// Sem a trava da sala, inserções sobrepostas sorteadas se esperam no EXCLUDE e dão deadlock (40P01);
// cem pedidos para o mesmo horário não reproduzem, por isso o sorteio.
func TestTrintaRodadasDePedidosSobrepostosSorteadosSemDeadlock(t *testing.T) {
	servidor := servidorDeTeste(t)
	for rodada := range 30 {
		dataDia := time.Date(2027, 3, 2+rodada, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		var pedidos []func() (*http.Request, error)
		for i := range 100 {
			inicio := 9*60 + 15*sortear(t, 16)   // de 09:00 a 12:45
			fim := inicio + 15*(1+sortear(t, 8)) // de 15 min a 2 h
			pedidos = append(pedidos, pedidoReserva(t, servidor, fmt.Sprintf("r%d-p%d", rodada, i),
				fmt.Sprintf("%sT%02d:%02d", dataDia, inicio/60, inicio%60), fmt.Sprintf("%sT%02d:%02d", dataDia, fim/60, fim%60)))
		}
		comeco := time.Now()

		codigos := disparar(t, servidor, pedidos)

		if demorou := time.Since(comeco); demorou >= 2*time.Second {
			t.Fatalf("rodada %d levou %s", rodada, demorou)
		}
		if codigos[http.StatusCreated]+codigos[http.StatusConflict] != 100 || codigos[http.StatusCreated] == 0 {
			t.Fatalf("rodada %d: %v", rodada, codigos)
		}
	}
}

func TestAsReservasContinuamDepoisDeReabrirOBanco(t *testing.T) {
	endereco := bancoteste.Endereco(t)
	primeiro := bancoteste.Abrir(t, endereco)
	if codigo, r := reservarComo(t, aplicacao(t, primeiro, agoraPadrao), "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00"); codigo != http.StatusCreated {
		t.Fatalf("veio %d %+v", codigo, r)
	}
	_ = primeiro.Close()

	reaberto := aplicacao(t, bancoteste.Abrir(t, endereco), agoraPadrao)

	if codigo, r := reservarComo(t, reaberto, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:00"); codigo != http.StatusConflict {
		t.Fatalf("a reserva sumiu: %d %+v", codigo, r)
	}
}

func sortear(t *testing.T, n int64) int {
	t.Helper()
	v, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		t.Fatal(err)
	}
	return int(v.Int64())
}
