package rotas_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
	"app/internal/negocio"
	"app/internal/rotas"
)

func TestListarNoLimiteDoInicioEDepoisDoHorarioDeVerao(t *testing.T) {
	t.Parallel()
	banco := bancoteste.Novo(t)
	agora := agoraPadrao
	app := rotas.Novas(banco, negocio.NovasReservas(banco, func() time.Time { return agora }))
	_, logo := reservarComo(t, app, "ana", "azul", "2027-03-02T09:00", "2027-03-02T10:00")
	_, verao := reservarComo(t, app, "ana", "verde", "2027-03-15T09:00", "2027-03-15T10:00")

	// 1 segundo antes de 09:00 em Nova York (14:00 UTC): as duas ainda são futuras.
	agora = time.Date(2027, 3, 2, 13, 59, 59, 0, time.UTC)
	codigo, lista, texto := listarComo(t, app, "ana")
	if codigo != http.StatusOK || len(lista) != 2 || lista[0].ID != logo.ID || lista[1].ID != verao.ID {
		t.Fatalf("1s antes do início: %d %s", codigo, texto)
	}
	if lista[1].Inicio != "2027-03-15T09:00:00-04:00" || lista[1].Fim != "2027-03-15T10:00:00-04:00" {
		t.Fatalf("deslocamento após horário de verão: %s", texto)
	}

	// No instante exato do início: a primeira deixou de ser futura.
	agora = time.Date(2027, 3, 2, 14, 0, 0, 0, time.UTC)
	codigo, lista, texto = listarComo(t, app, "ana")
	if codigo != http.StatusOK || len(lista) != 1 || lista[0].ID != verao.ID {
		t.Fatalf("no instante do início: %d %s", codigo, texto)
	}
}

func TestCancelarUmSegundoAntesDoInicioDa204(t *testing.T) {
	t.Parallel()
	banco := bancoteste.Novo(t)
	agora := agoraPadrao
	app := rotas.Novas(banco, negocio.NovasReservas(banco, func() time.Time { return agora }))
	_, r := reservarComo(t, app, "ana", "azul", "2027-03-02T09:00", "2027-03-02T10:00")

	agora = time.Date(2027, 3, 2, 13, 59, 59, 0, time.UTC)
	codigo, corpo := cancelarComo(t, app, "ana", r.ID)

	if codigo != http.StatusNoContent || corpo != "" {
		t.Fatalf("veio %d %s", codigo, corpo)
	}
	if codigo, lista, texto := listarComo(t, app, "ana"); codigo != http.StatusOK || len(lista) != 0 {
		t.Fatalf("lista depois de cancelar: %d %s", codigo, texto)
	}
}

func TestCancelarSimultaneoPelaDonaDaUm204EONove404(t *testing.T) {
	t.Parallel()
	const total = 10
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, r := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00")

	largada := make(chan struct{})
	codigos := make([]int, total)
	corpos := make([]string, total)
	var wg sync.WaitGroup
	for i := range total {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-largada
			codigos[i], corpos[i] = cancelarComo(t, app, "ana", r.ID)
		}(i)
	}
	close(largada)
	wg.Wait()

	var ok, naoEncontrou int
	for i := range total {
		switch codigos[i] {
		case http.StatusNoContent:
			ok++
		case http.StatusNotFound:
			if corpos[i] != `{"erro":"reserva não encontrada"}` {
				t.Fatalf("404 inesperado: %s", corpos[i])
			}
			naoEncontrou++
		default:
			t.Fatalf("pedido %d: %d %s", i, codigos[i], corpos[i])
		}
	}
	if ok != 1 || naoEncontrou != total-1 {
		t.Fatalf("esperava 1×204 e %d×404, veio %d×204 e %d×404", total-1, ok, naoEncontrou)
	}
}

func TestCancelarComLimiteDeTresLiberaNovaReserva(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, r1 := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00")
	reservarComo(t, app, "ana", "azul", "2027-03-11T09:00", "2027-03-11T10:00")
	reservarComo(t, app, "ana", "azul", "2027-03-12T09:00", "2027-03-12T10:00")
	if codigo, r := reservarComo(t, app, "ana", "azul", "2027-03-13T09:00", "2027-03-13T10:00"); codigo != http.StatusConflict {
		t.Fatalf("4ª antes de cancelar: %d %+v", codigo, r)
	}
	if codigo, corpo := cancelarComo(t, app, "ana", r1.ID); codigo != http.StatusNoContent {
		t.Fatalf("cancelar: %d %s", codigo, corpo)
	}

	codigo, r4 := reservarComo(t, app, "ana", "azul", "2027-03-13T09:00", "2027-03-13T10:00")

	if codigo != http.StatusCreated {
		t.Fatalf("4ª depois de cancelar: %d %+v", codigo, r4)
	}
	if codigo, lista, texto := listarComo(t, app, "ana"); codigo != http.StatusOK || len(lista) != 3 {
		t.Fatalf("lista final: %d %s", codigo, texto)
	}
}

func TestCancelarComIDEmMaiusculasEFormasAlternativas(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, daBia := reservarComo(t, app, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:00")
	_, daAna := reservarComo(t, app, "ana", "verde", "2027-03-10T09:00", "2027-03-10T10:00")
	codigoBase, corpoBase := cancelarComo(t, app, "ana", "0b0e3c1a-4d2f-4c8e-9a6b-1f2e3d4c5b6a")

	for nome, id := range map[string]string{
		"alheia em maiúsculas": strings.ToUpper(daBia.ID),
		"uuid com chaves":      "%7B" + daBia.ID + "%7D",
		"uuid com espaço":      daBia.ID + "%20",
		"uuid quebra de linha": daBia.ID + "%0a",
		"uuid nulo":            "00000000-0000-0000-0000-000000000000",
	} {
		t.Run(nome, func(t *testing.T) {
			codigo, corpo := cancelarComo(t, app, "ana", id)

			if codigo != codigoBase || corpo != corpoBase {
				t.Fatalf("veio %d %s, esperava %d %s", codigo, corpo, codigoBase, corpoBase)
			}
		})
	}
	if codigo, corpo := cancelarComo(t, app, "ana", strings.ToUpper(daAna.ID)); codigo != http.StatusNoContent || corpo != "" {
		t.Fatalf("própria em maiúsculas: %d %s", codigo, corpo)
	}
}

func TestCancelarEListarComDoisXPessoaDao401(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, r := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00")
	casos := []struct {
		nome, metodo, caminho, p1, p2 string
	}{
		{"cancelar diferentes", http.MethodDelete, "/reservas/" + r.ID, "ana", "bia"},
		{"cancelar iguais", http.MethodDelete, "/reservas/" + r.ID, "ana", "ana"},
		{"listar iguais", http.MethodGet, "/reservas", "ana", "ana"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			pedido := httptest.NewRequestWithContext(t.Context(), c.metodo, c.caminho, nil)
			pedido.Header.Add("X-Pessoa", c.p1)
			pedido.Header.Add("X-Pessoa", c.p2)
			gravador := httptest.NewRecorder()
			app.ServeHTTP(gravador, pedido)

			if gravador.Code != http.StatusUnauthorized {
				t.Fatalf("veio %d %s", gravador.Code, gravador.Body)
			}
		})
	}
	if codigo, lista, texto := listarComo(t, app, "ana"); codigo != http.StatusOK || len(lista) != 1 {
		t.Fatalf("a reserva sumiu: %d %s", codigo, texto)
	}
}

func TestCancelarReservaComecadaDeOutraPessoaDaOMesmo404DaInexistente(t *testing.T) {
	t.Parallel()
	banco := bancoteste.Novo(t)
	agora := agoraPadrao
	app := rotas.Novas(banco, negocio.NovasReservas(banco, func() time.Time { return agora }))
	_, r := reservarComo(t, app, "ana", "azul", "2027-03-02T09:00", "2027-03-02T10:00")
	agora = time.Date(2027, 3, 2, 14, 30, 0, 0, time.UTC)

	codigoAlheia, corpoAlheia := cancelarComo(t, app, "bia", r.ID)
	codigoInexistente, corpoInexistente := cancelarComo(t, app, "bia", "0b0e3c1a-4d2f-4c8e-9a6b-1f2e3d4c5b6a")

	if codigoAlheia != http.StatusNotFound || codigoAlheia != codigoInexistente || corpoAlheia != corpoInexistente {
		t.Fatalf("alheia começada: %d %s; inexistente: %d %s", codigoAlheia, corpoAlheia, codigoInexistente, corpoInexistente)
	}
}
