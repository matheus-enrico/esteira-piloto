package rotas_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
	"app/internal/negocio"
	"app/internal/rotas"
)

const corpoChave = `{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:30"}`

// reservarComChave manda o corpo como veio, com a Chave-Pedido, e devolve o código, a resposta e o texto cru.
func reservarComChave(t *testing.T, app http.Handler, pessoa, chave, corpo string) (int, resposta, string) {
	t.Helper()
	codigo, texto := pedir(t, app, http.MethodPost, "/reservas", corpo,
		map[string]string{"X-Pessoa": pessoa, "Chave-Pedido": chave})
	var r resposta
	if err := json.Unmarshal([]byte(texto), &r); err != nil {
		t.Fatalf("resposta não é JSON: %d %s", codigo, texto)
	}
	return codigo, r, texto
}

func TestRepetirOPedidoComAMesmaChaveDevolveAMesmaReserva(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	codigo, primeira, textoPrimeira := reservarComChave(t, app, "ana", "k1", corpoChave)
	if codigo != http.StatusCreated {
		t.Fatalf("primeira: %d %s", codigo, textoPrimeira)
	}

	codigo, segunda, textoSegunda := reservarComChave(t, app, "ana", "k1", corpoChave)

	if codigo != http.StatusCreated || segunda.ID != primeira.ID || textoSegunda != textoPrimeira {
		t.Fatalf("repetida: %d %s, esperava 201 %s", codigo, textoSegunda, textoPrimeira)
	}
	// Só uma reserva existe: o horário ficou ocupado uma vez, e ana ainda pode fazer mais duas.
	for _, c := range []struct {
		dia      string
		esperado int
	}{{"11", http.StatusCreated}, {"12", http.StatusCreated}, {"13", http.StatusConflict}} {
		if codigo, r := reservarComo(t, app, "ana", "verde", "2027-03-"+c.dia+"T09:00", "2027-03-"+c.dia+"T10:00"); codigo != c.esperado {
			t.Fatalf("dia %s: %d %+v, esperava %d", c.dia, codigo, r, c.esperado)
		}
	}
}

func dispararComCorpo(t *testing.T, servidor *httptest.Server, pedidos []func() (*http.Request, error)) (map[int]int, []string) {
	t.Helper()
	codigos := map[int]int{}
	corpos := make([]string, len(pedidos))
	var mu sync.Mutex
	var largada, fim sync.WaitGroup
	largada.Add(1)
	for i, montar := range pedidos {
		fim.Go(func() {
			pedido, err := montar()
			if err != nil {
				t.Error(err)
				return
			}
			largada.Wait()
			resp, err := servidor.Client().Do(pedido)
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = resp.Body.Close() }()
			b, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			codigos[resp.StatusCode]++
			corpos[i] = strings.TrimSpace(string(b))
			mu.Unlock()
		})
	}
	largada.Done()
	fim.Wait()
	return codigos, corpos
}

func TestVinteRepeticoesSimultaneasComAMesmaChaveCriamUmaReservaSo(t *testing.T) {
	servidor := servidorDeTeste(t)
	var pedidos []func() (*http.Request, error)
	for range 20 {
		pedidos = append(pedidos, func() (*http.Request, error) {
			pedido, err := http.NewRequestWithContext(t.Context(), http.MethodPost, servidor.URL+"/reservas", strings.NewReader(corpoChave))
			if err == nil {
				pedido.Header.Set("X-Pessoa", "ana")
				pedido.Header.Set("Chave-Pedido", "k1")
			}
			return pedido, err
		})
	}

	codigos, corpos := dispararComCorpo(t, servidor, pedidos)

	if codigos[http.StatusCreated] != 20 {
		t.Fatalf("veio %v, esperava 20×201", codigos)
	}
	for i := 1; i < len(corpos); i++ {
		if corpos[i] != corpos[0] {
			t.Fatalf("resposta %d difere da 0: %s vs %s", i, corpos[i], corpos[0])
		}
	}
	// Uma reserva só: o mesmo horário, sem chave, colide; e ana ainda pode fazer mais duas.
	if codigo, r := reservarComo(t, servidor.Config.Handler, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:30"); codigo != http.StatusConflict {
		t.Fatalf("o horário ficou livre: %d %+v", codigo, r)
	}
	for _, dia := range []string{"11", "12"} {
		if codigo, r := reservarComo(t, servidor.Config.Handler, "ana", "verde", "2027-03-"+dia+"T09:00", "2027-03-"+dia+"T10:00"); codigo != http.StatusCreated {
			t.Fatalf("dia %s: %d %+v: há mais de uma reserva com a chave", dia, codigo, r)
		}
	}
}

func TestMesmaChaveComOutroConteudoDa422(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	if codigo, _, texto := reservarComChave(t, app, "ana", "k1", corpoChave); codigo != http.StatusCreated {
		t.Fatalf("primeira: %d %s", codigo, texto)
	}
	for nome, corpo := range map[string]string{
		"outra sala":   `{"sala":"verde","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:30"}`,
		"outro início": `{"sala":"azul","inicio":"2027-03-10T09:15","fim":"2027-03-10T10:30"}`,
		"outro fim":    `{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:45"}`,
	} {
		t.Run(nome, func(t *testing.T) {
			codigo, r, texto := reservarComChave(t, app, "ana", "k1", corpo)

			if codigo != http.StatusUnprocessableEntity || !strings.Contains(r.Erro, "Chave-Pedido") {
				t.Fatalf("veio %d %s", codigo, texto)
			}
		})
	}
	// Nenhum dos pedidos recusados criou reserva: verde às 09:00 continua livre.
	if codigo, r := reservarComo(t, app, "bia", "verde", "2027-03-10T09:00", "2027-03-10T10:30"); codigo != http.StatusCreated {
		t.Fatalf("verde: %d %+v", codigo, r)
	}
}

func TestOMesmoPedidoEscritoDeOutroJeitoEOMesmoConteudo(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, primeira, texto := reservarComChave(t, app, "ana", "k1", corpoChave)

	codigo, segunda, textoSegunda := reservarComChave(t, app, "ana", "k1",
		` { "fim" : "2027-03-10T10:30", "inicio":"2027-03-10T\u00309:00", "sala":"az\u0075l" } `)

	if codigo != http.StatusCreated || segunda.ID != primeira.ID || textoSegunda != texto {
		t.Fatalf("veio %d %s, esperava 201 %s", codigo, textoSegunda, texto)
	}
}

func TestAMesmaChaveUsadaPorOutraPessoaCriaAReservaDela(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, daAna, _ := reservarComChave(t, app, "ana", "k1", corpoChave)

	codigo, daBia, texto := reservarComChave(t, app, "bia", "k1",
		`{"sala":"verde","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:30"}`)

	if codigo != http.StatusCreated || daBia.ID == daAna.ID || daBia.Pessoa != "bia" || daBia.Sala != "verde" {
		t.Fatalf("veio %d %s", codigo, texto)
	}
	// E uma terceira pessoa com a mesma chave e o mesmo conteúdo da ana não recebe a reserva da ana: colide.
	if codigo, _, texto := reservarComChave(t, app, "carla", "k1", corpoChave); codigo != http.StatusConflict {
		t.Fatalf("carla com a mesma chave e pedido da ana: %d %s", codigo, texto)
	}
}

var chavesInvalidas = map[string]string{
	"vazia":            "",
	"65 caracteres":    strings.Repeat("a", 65),
	"65 runas de 2 B":  strings.Repeat("é", 65),
	"byte inválido":    "k\xff",
	"só byte inválido": "\xff",
	"byte nulo":        "k\x00",
	"tabulação":        "k\t1",
	"quebra de linha":  "k\n",
	"DEL":              "k\x7f",
	"controle 0x1f":    "\x1f",
}

func TestChaveForaDoFormatoDa422(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for nome, chave := range chavesInvalidas {
		t.Run(nome, func(t *testing.T) {
			codigo, r, texto := reservarComChave(t, app, "ana", chave, corpoChave)

			if codigo != http.StatusUnprocessableEntity || !strings.Contains(r.Erro, "Chave-Pedido") {
				t.Fatalf("veio %d %s", codigo, texto)
			}
		})
	}
}

// Com o banco fechado, chegar a ele daria 503: o 422 mostra que a chave foi recusada antes.
func TestChaveForaDoFormatoNaoChegaAoBanco(t *testing.T) {
	banco := bancoteste.Novo(t)
	_ = banco.Close()
	app := aplicacao(t, banco, agoraPadrao)
	for nome, chave := range chavesInvalidas {
		t.Run(nome, func(t *testing.T) {
			if codigo, _, texto := reservarComChave(t, app, "ana", chave, corpoChave); codigo != http.StatusUnprocessableEntity {
				t.Fatalf("veio %d %s", codigo, texto)
			}
		})
	}
}

func TestAceitaChaveDe64Caracteres(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for i, chave := range []string{strings.Repeat("a", 64), strings.Repeat("é", 64), strings.Repeat("r", 63) + " ", "k"} {
		corpo := `{"sala":"azul","inicio":"2027-03-1` + strconv.Itoa(i) + `T09:00","fim":"2027-03-1` + strconv.Itoa(i) + `T10:00"}`
		pessoa := "ana-" + strconv.Itoa(i)
		codigo, primeira, textoPrimeira := reservarComChave(t, app, pessoa, chave, corpo)
		if codigo != http.StatusCreated {
			t.Fatalf("chave %d primeira: veio %d %s", i, codigo, textoPrimeira)
		}

		codigo, segunda, texto := reservarComChave(t, app, pessoa, chave, corpo)

		if codigo != http.StatusCreated || segunda.ID != primeira.ID {
			t.Fatalf("chave %d: veio %d %s", i, codigo, texto)
		}
	}
}

func TestDoisCabecalhosChavePedidoDao422(t *testing.T) {
	banco := bancoteste.Novo(t)
	app := aplicacao(t, banco, agoraPadrao)
	for nome, chaves := range map[string][]string{"iguais": {"k1", "k1"}, "diferentes": {"k1", "k2"}} {
		t.Run(nome, func(t *testing.T) {
			pedido := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/reservas", strings.NewReader(corpoChave))
			pedido.Header.Set("X-Pessoa", "ana")
			for _, chave := range chaves {
				pedido.Header.Add("Chave-Pedido", chave)
			}
			gravador := httptest.NewRecorder()

			app.ServeHTTP(gravador, pedido)

			var r resposta
			if gravador.Code != http.StatusUnprocessableEntity || json.Unmarshal(gravador.Body.Bytes(), &r) != nil ||
				!strings.Contains(r.Erro, "Chave-Pedido") {
				t.Fatalf("veio %d %s", gravador.Code, gravador.Body.String())
			}
		})
	}
	if codigo, r := reservarComo(t, app, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:30"); codigo != http.StatusCreated {
		t.Fatalf("um pedido recusado criou reserva: %d %+v", codigo, r)
	}
}

func TestRetryComAChaveDepoisDoHorarioDevolveAReservaOriginal(t *testing.T) {
	banco := bancoteste.Novo(t)
	var agora atomic.Pointer[time.Time]
	// 1º de março de 2027, 08:59 em Nova York.
	agora.Store(new(time.Date(2027, 3, 1, 13, 59, 0, 0, time.UTC)))
	app := rotas.Novas(banco, negocio.NovasReservas(banco, func() time.Time { return *agora.Load() }))
	corpo := `{"sala":"azul","inicio":"2027-03-01T09:00","fim":"2027-03-01T10:00"}`
	codigo, original, texto := reservarComChave(t, app, "ana", "k1", corpo)
	if codigo != http.StatusCreated {
		t.Fatalf("às 08:59: %d %s", codigo, texto)
	}
	agora.Store(new(time.Date(2027, 3, 1, 14, 1, 0, 0, time.UTC))) // 09:01: a reserva já começou

	if codigo, repetida, textoRepetida := reservarComChave(t, app, "ana", "k1", corpo); codigo != http.StatusCreated || repetida.ID != original.ID || textoRepetida != texto {
		t.Fatalf("às 09:01: %d %s, esperava 201 %s", codigo, textoRepetida, texto)
	}
	if codigo, r, texto := reservarComChave(t, app, "ana", "k1", `{"sala":"verde","inicio":"2027-03-01T09:00","fim":"2027-03-01T10:00"}`); codigo != http.StatusUnprocessableEntity || !strings.Contains(r.Erro, "Chave-Pedido") {
		t.Fatalf("às 09:01 outro conteúdo: %d %s", codigo, texto)
	}
}

// cancelarComChave reserva com a chave k1 e cancela pela rota; devolve a resposta original.
func cancelarComChave(t *testing.T, app http.Handler) (resposta, string) {
	t.Helper()
	codigo, original, texto := reservarComChave(t, app, "ana", "k1", corpoChave)
	if codigo != http.StatusCreated {
		t.Fatalf("reservar: %d %s", codigo, texto)
	}
	if codigo, corpo := cancelarComo(t, app, "ana", original.ID); codigo != http.StatusNoContent {
		t.Fatalf("cancelar: %d %s", codigo, corpo)
	}
	return original, texto
}

func TestDepoisDeCancelarAMesmaChaveDevolveAReservaOriginalSemCriarOutra(t *testing.T) {
	endereco := bancoteste.Endereco(t)
	app := aplicacao(t, bancoteste.Abrir(t, endereco), agoraPadrao)
	original, texto := cancelarComChave(t, app)

	codigo, repetida, textoRepetida := reservarComChave(t, app, "ana", "k1", corpoChave)

	if codigo != http.StatusCreated || repetida.ID != original.ID || textoRepetida != texto {
		t.Fatalf("repetida: %d %s, esperava 201 %s", codigo, textoRepetida, texto)
	}
	if codigo, lista, texto := listarComo(t, app, "ana"); codigo != http.StatusOK || len(lista) != 0 {
		t.Fatalf("a repetição recriou a reserva: %d %s", codigo, texto)
	}
	if n := contarReservas(t, endereco); n != 0 {
		t.Fatalf("a repetição criou %d reserva(s)", n)
	}
	// A reserva devolvida pela chave continua cancelada: cancelar de novo é 404.
	if codigo, corpo := cancelarComo(t, app, "ana", repetida.ID); codigo != http.StatusNotFound {
		t.Fatalf("cancelar a devolvida: %d %s", codigo, corpo)
	}
}

func TestDepoisDeCancelarAChaveValeMesmoComOHorarioOcupadoEOutroConteudoDa422(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, texto := cancelarComChave(t, app)
	if codigo, r := reservarComo(t, app, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:30"); codigo != http.StatusCreated {
		t.Fatalf("bia: %d %+v", codigo, r)
	}

	codigo, _, textoRepetida := reservarComChave(t, app, "ana", "k1", corpoChave)

	if codigo != http.StatusCreated || textoRepetida != texto {
		t.Fatalf("com o horário ocupado: %d %s, esperava 201 %s", codigo, textoRepetida, texto)
	}
	if codigo, r, texto := reservarComChave(t, app, "ana", "k1", `{"sala":"verde","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:30"}`); codigo != http.StatusUnprocessableEntity || !strings.Contains(r.Erro, "Chave-Pedido") {
		t.Fatalf("outro conteúdo: %d %s", codigo, texto)
	}
}

func TestRetryComLimiteDeReservasAtingidoDevolveAReservaOriginal(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	codigo, original, texto := reservarComChave(t, app, "ana", "k1", corpoChave)
	if codigo != http.StatusCreated {
		t.Fatalf("primeira: %d %s", codigo, texto)
	}
	for _, dia := range []string{"11", "12"} {
		if codigo, r := reservarComo(t, app, "ana", "verde", "2027-03-"+dia+"T09:00", "2027-03-"+dia+"T10:00"); codigo != http.StatusCreated {
			t.Fatalf("dia %s: %d %+v", dia, codigo, r)
		}
	}

	codigo, repetida, textoRepetida := reservarComChave(t, app, "ana", "k1", corpoChave)

	if codigo != http.StatusCreated || repetida.ID != original.ID || textoRepetida != texto {
		t.Fatalf("repetida com 3 futuras: %d %s, esperava 201 %s", codigo, textoRepetida, texto)
	}
}

func TestPedidoRecusadoNaoQueimaAChave(t *testing.T) {
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	if codigo, r := reservarComo(t, app, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:30"); codigo != http.StatusCreated {
		t.Fatalf("bia: %d %+v", codigo, r)
	}
	for _, c := range []struct {
		nome, corpo string
		esperado    int
	}{
		{"passado", `{"sala":"verde","inicio":"2027-02-01T09:00","fim":"2027-02-01T10:00"}`, http.StatusUnprocessableEntity},
		{"sala inexistente", `{"sala":"roxa","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}`, http.StatusNotFound},
		{"sobreposição", corpoChave, http.StatusConflict},
	} {
		t.Run(c.nome, func(t *testing.T) {
			if codigo, _, texto := reservarComChave(t, app, "ana", "k1", c.corpo); codigo != c.esperado {
				t.Fatalf("veio %d %s", codigo, texto)
			}
		})
	}

	codigo, r, texto := reservarComChave(t, app, "ana", "k1", `{"sala":"verde","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:30"}`)

	if codigo != http.StatusCreated || r.Sala != "verde" {
		t.Fatalf("chave foi queimada por erro: %d %s", codigo, texto)
	}
}
