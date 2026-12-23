package rotas_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"app/internal/dados"
	"app/internal/dados/bancoteste"
)

func TestLivresDiaCheioDevolveListaVaziaEReservaAs07hNaoDeixaIntervaloVazio(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for _, p := range []struct{ pessoa, inicio, fim string }{
		{"p1", "2027-03-10T07:00", "2027-03-10T11:00"},
		{"p2", "2027-03-10T11:00", "2027-03-10T15:00"},
		{"p3", "2027-03-10T15:00", "2027-03-10T19:00"},
		{"p4", "2027-03-10T19:00", "2027-03-10T22:00"},
	} {
		if codigo, r := reservarComo(t, app, p.pessoa, "azul", p.inicio, p.fim); codigo != http.StatusCreated {
			t.Fatalf("%+v: %d %+v", p, codigo, r)
		}
	}
	if codigo, r := reservarComo(t, app, "p5", "verde", "2027-03-10T07:00", "2027-03-10T08:30"); codigo != http.StatusCreated {
		t.Fatalf("verde 07:00: %d %+v", codigo, r)
	}

	codigo, corpo := livresComo(t, app, "ana", "/salas/azul/livres?dia=2027-03-10")
	if codigo != http.StatusOK || corpo != "[]" {
		t.Fatalf("dia cheio veio %d %s", codigo, corpo)
	}

	codigo, corpo = livresComo(t, app, "ana", "/salas/verde/livres?dia=2027-03-10")
	esperado := `[{"inicio":"2027-03-10T08:30:00-05:00","fim":"2027-03-10T22:00:00-05:00"}]`
	if codigo != http.StatusOK || corpo != esperado {
		t.Fatalf("reserva às 07:00 veio %d %s", codigo, corpo)
	}

	codigo, corpo = livresComo(t, app, "ana", "/salas/amarela/livres?dia=2027-03-10")
	esperadoAmarela := `[{"inicio":"2027-03-10T07:00:00-05:00","fim":"2027-03-10T22:00:00-05:00"}]`
	if codigo != http.StatusOK || corpo != esperadoAmarela {
		t.Fatalf("amarela vazia veio %d %s", codigo, corpo)
	}
}

func TestLivresNaVoltaDoHorarioDeVeraoEBissexto(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	casos := []struct {
		nome, dia string
		codigo    int
		corpo     string
	}{
		{"volta do horário de verão", "2027-11-07", http.StatusOK, `[{"inicio":"2027-11-07T07:00:00-05:00","fim":"2027-11-07T22:00:00-05:00"}]`},
		{"bissexto válido", "2028-02-29", http.StatusOK, `[{"inicio":"2028-02-29T07:00:00-05:00","fim":"2028-02-29T22:00:00-05:00"}]`},
		{"não bissexto", "2027-02-29", http.StatusUnprocessableEntity, `{"erro":"dia deve estar no formato AAAA-MM-DD"}`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, corpo := livresComo(t, app, "ana", "/salas/azul/livres?dia="+c.dia)
			if codigo != c.codigo || corpo != c.corpo {
				t.Fatalf("veio %d %s", codigo, corpo)
			}
		})
	}
}

func TestLivresBordasDeDiaESalaSemNenhum500(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	salaNaoEncontrada := `{"erro":"sala não encontrada"}`
	diaInvalido := `{"erro":"dia deve estar no formato AAAA-MM-DD"}`
	casos := []struct {
		caminho string
		codigo  int
		corpo   string
	}{
		{"/salas/azul/livres?dia=", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/azul/livres?dia=2027-03-10%20", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/azul/livres?dia=+2027-03-10", http.StatusUnprocessableEntity, diaInvalido},
		{"/salas/a/livres?dia=2027-03-10", http.StatusNotFound, salaNaoEncontrada},
		{"/salas/aaaaaaaaaaaaaaaaaaaa/livres?dia=2027-03-10", http.StatusNotFound, salaNaoEncontrada},
		{"/salas/azul/livres?dia=0001-01-01", http.StatusOK, `[{"inicio":"0001-01-01T07:00:00-04:56","fim":"0001-01-01T22:00:00-04:56"}]`},
		{"/salas/azul/livres?dia=9999-12-31", http.StatusOK, `[{"inicio":"9999-12-31T07:00:00-05:00","fim":"9999-12-31T22:00:00-05:00"}]`},
		{"/salas/azul/livres?dia=2027-03-10&%ff=1", http.StatusOK, `[{"inicio":"2027-03-10T07:00:00-05:00","fim":"2027-03-10T22:00:00-05:00"}]`},
		{"/salas/azul/livres?dia=2027-03-10&dia=2027-03-11", http.StatusOK, `[{"inicio":"2027-03-10T07:00:00-05:00","fim":"2027-03-10T22:00:00-05:00"}]`},
	}
	for _, c := range casos {
		t.Run(c.caminho, func(t *testing.T) {
			codigo, corpo := livresComo(t, app, "ana", c.caminho)
			if codigo != c.codigo || corpo != c.corpo {
				t.Fatalf("veio %d %s", codigo, corpo)
			}
		})
	}
}

func TestLivresComDoisXPessoaDa401(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for nome, pessoas := range map[string][]string{
		"iguais":     {"ana", "ana"},
		"diferentes": {"ana", "bia"},
	} {
		t.Run(nome, func(t *testing.T) {
			pedido := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/salas/azul/livres?dia=2027-03-10", nil)
			for _, p := range pessoas {
				pedido.Header.Add("X-Pessoa", p)
			}
			gravador := httptest.NewRecorder()
			app.ServeHTTP(gravador, pedido)
			if gravador.Code != http.StatusUnauthorized {
				t.Fatalf("veio %d %s", gravador.Code, gravador.Body)
			}
		})
	}
}

func TestLivresAntesDaMigracaoEComBancoForaDa503SemVazarDados(t *testing.T) {
	log := gravarLog(t)
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.Recusa)
	app := aplicacao(t, abrirPor(t, intermediario.Endereco(), dados.Migracoes()), agoraPadrao)
	time.Sleep(1200 * time.Millisecond)

	codigo, corpo := livresComo(t, app, pessoaVigiada, "/salas/azul/livres?dia=2027-03-10")
	if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
		t.Fatalf("banco recusando veio %d %s", codigo, corpo)
	}
	semSQLNemPessoa(t, corpo, log.String())

	endereco := bancoteste.Endereco(t)
	direto := conectar(t, endereco)
	if _, err := direto.ExecContext(t.Context(), "CREATE TABLE liberado (id INT)"); err != nil {
		t.Fatal(err)
	}
	appTrava := aplicacao(t, abrirPor(t, endereco, bancoteste.MigracoesComTrava(t)), agoraPadrao)
	time.Sleep(1200 * time.Millisecond)

	codigo, corpo = livresComo(t, appTrava, pessoaVigiada, "/salas/azul/livres?dia=2027-03-10")
	if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
		t.Fatalf("antes da migração veio %d %s", codigo, corpo)
	}
	semSQLNemPessoa(t, corpo, log.String())
}

func TestLivresCancelaEReabreExatamenteOsIntervalos(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	codigo, r := reservarComo(t, app, "ana", "azul", "2027-03-10T09:00", "2027-03-10T10:00")
	if codigo != http.StatusCreated {
		t.Fatalf("reservar: %d %+v", codigo, r)
	}
	esperadoComReserva := `[{"inicio":"2027-03-10T07:00:00-05:00","fim":"2027-03-10T09:00:00-05:00"},` +
		`{"inicio":"2027-03-10T10:00:00-05:00","fim":"2027-03-10T22:00:00-05:00"}]`
	if codigo, corpo := livresComo(t, app, "bia", "/salas/azul/livres?dia=2027-03-10"); codigo != http.StatusOK || corpo != esperadoComReserva {
		t.Fatalf("com reserva veio %d %s", codigo, corpo)
	}

	if codigo, corpo := cancelarComo(t, app, "ana", r.ID); codigo != http.StatusNoContent {
		t.Fatalf("cancelar: %d %s", codigo, corpo)
	}

	esperadoLivre := `[{"inicio":"2027-03-10T07:00:00-05:00","fim":"2027-03-10T22:00:00-05:00"}]`
	if codigo, corpo := livresComo(t, app, "bia", "/salas/azul/livres?dia=2027-03-10"); codigo != http.StatusOK || corpo != esperadoLivre {
		t.Fatalf("após cancelar veio %d %s", codigo, corpo)
	}
}
