package rotas_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// pedidoDeReserva é um POST /reservas; sem Chave, vai sem o cabeçalho Chave-Pedido.
type pedidoDeReserva struct {
	Pessoa, Chave string
	trecho
}

type retorno struct {
	Codigo int
	Corpo  string
}

func (p pedidoDeReserva) cabecalhos() map[string]string {
	cabecalhos := map[string]string{"X-Pessoa": p.Pessoa}
	if p.Chave != "" {
		cabecalhos["Chave-Pedido"] = p.Chave
	}
	return cabecalhos
}

func (p pedidoDeReserva) mandar(t *testing.T, servidor *httptest.Server, largada *sync.WaitGroup) (retorno, error) {
	pedido, err := http.NewRequestWithContext(t.Context(), http.MethodPost, servidor.URL+"/reservas", strings.NewReader(p.corpo()))
	if err != nil {
		return retorno{}, err
	}
	for nome, valor := range p.cabecalhos() {
		pedido.Header.Set(nome, valor)
	}
	largada.Wait()
	resposta, err := servidor.Client().Do(pedido)
	if err != nil {
		return retorno{}, err
	}
	defer func() { _ = resposta.Body.Close() }()
	corpo, err := io.ReadAll(resposta.Body)
	return retorno{resposta.StatusCode, strings.TrimSpace(string(corpo))}, err
}

// dispararReservas manda todos os pedidos juntos ao servidor de verdade; cada retorno fica na posição do seu pedido.
func dispararReservas(t *testing.T, servidor *httptest.Server, pedidos []pedidoDeReserva) []retorno {
	t.Helper()
	retornos := make([]retorno, len(pedidos))
	var largada, fim sync.WaitGroup
	largada.Add(1)
	for i, p := range pedidos {
		fim.Go(func() {
			var err error
			if retornos[i], err = p.mandar(t, servidor, &largada); err != nil {
				t.Errorf("%+v: %v", p, err)
			}
		})
	}
	largada.Done()
	fim.Wait()
	return retornos
}

func contarCodigos(retornos []retorno) map[int]int {
	codigos := map[int]int{}
	for _, r := range retornos {
		codigos[r.Codigo]++
	}
	return codigos
}

// mostrar escreve o caso sorteado inteiro, um pedido por linha com o que voltou.
func mostrar(pedidos []pedidoDeReserva, retornos []retorno) string {
	var texto strings.Builder
	for i, p := range pedidos {
		fmt.Fprintf(&texto, "%+v => %d %s\n", p, retornos[i].Codigo, retornos[i].Corpo)
	}
	return texto.String()
}
