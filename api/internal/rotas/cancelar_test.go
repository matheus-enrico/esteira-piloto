package rotas_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
	"app/internal/negocio"
	"app/internal/rotas"
)

func listarComo(t *testing.T, app http.Handler, pessoa string) (int, []resposta, string) {
	t.Helper()
	codigo, texto := pedir(t, app, http.MethodGet, "/reservas", "", map[string]string{"X-Pessoa": pessoa})
	var lista []resposta
	if codigo == http.StatusOK {
		if err := json.Unmarshal([]byte(texto), &lista); err != nil {
			t.Fatalf("lista não é JSON: %d %s", codigo, texto)
		}
	}
	return codigo, lista, texto
}

func inicios(lista []resposta) []string {
	saida := []string{}
	for _, r := range lista {
		saida = append(saida, r.Sala+" "+r.Inicio)
	}
	return saida
}

func TestListaSoAsReservasFuturasDeQuemPedeDaMaisProximaParaAMaisDistante(t *testing.T) {
	t.Parallel()
	banco := bancoteste.Novo(t)
	app := aplicacao(t, banco, agoraPadrao)
	for _, p := range []struct{ pessoa, sala, inicio, fim string }{
		{"ana", "verde", "2027-03-12T09:00", "2027-03-12T10:00"},
		{"bia", "azul", "2027-03-03T09:00", "2027-03-03T10:00"},
		{"ana", "azul", "2027-03-02T09:00", "2027-03-02T10:00"},
		{"ana", "amarela", "2027-03-10T14:00", "2027-03-10T15:00"},
	} {
		if codigo, r := reservarComo(t, app, p.pessoa, p.sala, p.inicio, p.fim); codigo != http.StatusCreated {
			t.Fatalf("%+v: %d %+v", p, codigo, r)
		}
	}
	// 2 de março, 09:30 em Nova York: a reserva das 09:00 da ana já começou.
	depois := aplicacao(t, banco, agoraPadrao.Add(25*time.Hour+30*time.Minute))

	codigo, lista, texto := listarComo(t, depois, "ana")

	esperado := []string{"amarela 2027-03-10T14:00:00-05:00", "verde 2027-03-12T09:00:00-05:00"}
	if codigo != http.StatusOK || len(lista) != 2 || inicios(lista)[0] != esperado[0] || inicios(lista)[1] != esperado[1] {
		t.Fatalf("veio %d %s", codigo, texto)
	}
	if lista[0].Pessoa != "ana" || lista[0].Fim != "2027-03-10T15:00:00-05:00" || !formatoUUID.MatchString(lista[0].ID) {
		t.Fatalf("veio %s", texto)
	}
}

func TestSemReservasAListaVemVazia(t *testing.T) {
	t.Parallel()
	codigo, _, texto := listarComo(t, aplicacao(t, bancoteste.Novo(t), agoraPadrao), "ana")

	if codigo != http.StatusOK || texto != "[]" {
		t.Fatalf("veio %d %s", codigo, texto)
	}
}

func cancelarComo(t *testing.T, app http.Handler, pessoa, id string) (int, string) {
	t.Helper()
	return pedir(t, app, http.MethodDelete, "/reservas/"+id, "", map[string]string{"X-Pessoa": pessoa})
}

func TestCancelarAPropriaReservaFuturaDa204ESomeDaListaERepetirDa404(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, fica := reservarComo(t, app, "ana", "azul", "2027-03-11T09:00", "2027-03-11T10:00")
	_, sai := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00")

	codigo, texto := cancelarComo(t, app, "ana", sai.ID)

	if codigo != http.StatusNoContent || texto != "" {
		t.Fatalf("veio %d %s", codigo, texto)
	}
	if codigo, lista, texto := listarComo(t, app, "ana"); codigo != http.StatusOK || len(lista) != 1 || lista[0].ID != fica.ID {
		t.Fatalf("lista depois de cancelar: %d %s", codigo, texto)
	}
	if codigo, texto := cancelarComo(t, app, "ana", sai.ID); codigo != http.StatusNotFound {
		t.Fatalf("repetir: %d %s", codigo, texto)
	}
}

func TestReservaAlheiaInexistenteEIdQueNaoEUUIDDaoOMesmo404(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, daBia := reservarComo(t, app, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:00")
	codigoBase, corpoBase := cancelarComo(t, app, "ana", daBia.ID)
	if codigoBase != http.StatusNotFound || corpoBase != `{"erro":"reserva não encontrada"}` {
		t.Fatalf("alheia: %d %s", codigoBase, corpoBase)
	}
	for nome, id := range map[string]string{
		"inexistente":    "0b0e3c1a-4d2f-4c8e-9a6b-1f2e3d4c5b6a",
		"não é uuid":     "abc",
		"byte inválido":  "%ff",
		"byte nulo":      "%00",
		"uuid e sobra":   daBia.ID + "x",
		"uuid sem hífen": "0b0e3c1a4d2f4c8e9a6b1f2e3d4c5b6a",
	} {
		t.Run(nome, func(t *testing.T) {
			codigo, corpo := cancelarComo(t, app, "ana", id)

			if codigo != codigoBase || corpo != corpoBase {
				t.Fatalf("veio %d %s, esperava %d %s", codigo, corpo, codigoBase, corpoBase)
			}
		})
	}
	if codigo, lista, texto := listarComo(t, app, "bia"); codigo != http.StatusOK || len(lista) != 1 {
		t.Fatalf("a reserva da bia sumiu: %d %s", codigo, texto)
	}
}

func TestReservaQueJaComecouNaoSeCancelaCom409(t *testing.T) {
	t.Parallel()
	banco := bancoteste.Novo(t)
	agora := agoraPadrao
	// O relógio avança no mesmo banco, como no servidor de verdade.
	app := rotas.Novas(banco, negocio.NovasReservas(banco, func() time.Time { return agora }))
	_, r := reservarComo(t, app, "ana", "azul", "2027-03-02T09:00", "2027-03-02T10:00")
	_, outra := reservarComo(t, app, "ana", "azul", "2027-03-02T10:00", "2027-03-02T11:00")
	casos := []struct {
		nome  string
		agora time.Time
		id    string
	}{
		// 09:00 em Nova York (14:00 UTC): no instante em que começa já não é futura.
		{"no instante em que começa", time.Date(2027, 3, 2, 14, 0, 0, 0, time.UTC), r.ID},
		{"no meio", time.Date(2027, 3, 2, 14, 30, 0, 0, time.UTC), r.ID},
		{"depois de terminar", time.Date(2027, 3, 2, 17, 0, 0, 0, time.UTC), outra.ID},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			agora = c.agora

			codigo, corpo := cancelarComo(t, app, "ana", c.id)

			if codigo != http.StatusConflict || corpo != `{"erro":"a reserva já começou e não pode ser cancelada"}` {
				t.Fatalf("veio %d %s", codigo, corpo)
			}
		})
	}
	// Para outra pessoa, a reserva começada continua sendo a mesma de quem não existe.
	if codigo, corpo := cancelarComo(t, app, "bia", r.ID); codigo != http.StatusNotFound {
		t.Fatalf("bia: %d %s", codigo, corpo)
	}
}

func TestDepoisDeCancelarOHorarioPodeSerReservadoDeNovo(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, r := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00")
	if codigo, r := reservarComo(t, app, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:00"); codigo != http.StatusConflict {
		t.Fatalf("antes de cancelar: %d %+v", codigo, r)
	}
	if codigo, corpo := cancelarComo(t, app, "ana", r.ID); codigo != http.StatusNoContent {
		t.Fatalf("cancelar: %d %s", codigo, corpo)
	}

	codigo, nova := reservarComo(t, app, "bia", "azul", "2027-03-10T09:00", "2027-03-10T10:00")

	if codigo != http.StatusCreated || nova.ID == r.ID {
		t.Fatalf("veio %d %+v", codigo, nova)
	}
}

func TestSemXPessoaValidoListarECancelarDao401(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	_, r := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00")
	pessoas := map[string]map[string]string{
		"sem cabeçalho": {},
		"vazio":         {"X-Pessoa": ""},
		"maiúscula":     {"X-Pessoa": "Ana"},
		"byte inválido": {"X-Pessoa": "ana\xff"},
	}
	rotasComPessoa := map[string]string{
		"listar":                     http.MethodGet + " /reservas",
		"cancelar a reserva":         http.MethodDelete + " /reservas/" + r.ID,
		"cancelar id que não é uuid": http.MethodDelete + " /reservas/%ff",
	}
	for nomeRota, rota := range rotasComPessoa {
		metodo, caminho, _ := strings.Cut(rota, " ")
		for nome, cabecalhos := range pessoas {
			t.Run(nomeRota+" "+nome, func(t *testing.T) {
				codigo, texto := pedir(t, app, metodo, caminho, "", cabecalhos)

				var corpo resposta
				if codigo != http.StatusUnauthorized || json.Unmarshal([]byte(texto), &corpo) != nil || !strings.Contains(corpo.Erro, "X-Pessoa") {
					t.Fatalf("veio %d %s", codigo, texto)
				}
			})
		}
	}
	// Dois X-Pessoa, mesmo válidos, também são 401: qual valeria seria escolha do servidor.
	pedido := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/reservas", nil)
	pedido.Header.Add("X-Pessoa", "ana")
	pedido.Header.Add("X-Pessoa", "bia")
	gravador := httptest.NewRecorder()
	app.ServeHTTP(gravador, pedido)
	if gravador.Code != http.StatusUnauthorized {
		t.Fatalf("dois X-Pessoa: %d %s", gravador.Code, gravador.Body)
	}
	if codigo, lista, texto := listarComo(t, app, "ana"); codigo != http.StatusOK || len(lista) != 1 {
		t.Fatalf("a reserva sumiu: %d %s", codigo, texto)
	}
}
