package rotas_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
)

const idDoCancelar = "7d1f0a52-93c4-4b1e-8f6d-2a5b8c9e0f13"

// rotasComBanco são todas as que consultam o banco, com um pedido certo para cada uma.
var rotasComBanco = []struct{ metodo, caminho, corpo string }{
	{http.MethodPost, "/reservas", pedidoAzul},
	{http.MethodGet, "/reservas", ""},
	{http.MethodDelete, "/reservas/" + idDoCancelar, ""},
	{http.MethodGet, "/salas/azul/livres?dia=2027-03-10", ""},
}

func TestTodaRotaDa503ComOBancoNoArAntesDaMigracaoTerminar(t *testing.T) {
	t.Parallel()
	endereco := bancoteste.Endereco(t)
	app := aplicacao(t, abrirPor(t, endereco, bancoteste.MigracoesComTrava(t)), agoraPadrao)
	direto := conectar(t, endereco)
	// Com as tabelas criadas e só a última migração faltando, uma rota sem a barreira responderia certo.
	for limite, existe := time.Now().Add(10*time.Second), false; !existe; time.Sleep(5 * time.Millisecond) {
		if err := direto.QueryRowContext(t.Context(), "SELECT to_regclass('chaves') IS NOT NULL").Scan(&existe); err != nil {
			t.Fatal(err)
		}
		if time.Now().After(limite) {
			t.Fatal("as tabelas não apareceram em 10 s")
		}
	}

	// A reserva a cancelar existe e é de quem pede: sem a barreira, o DELETE daria 204.
	if _, err := direto.ExecContext(t.Context(), `INSERT INTO reservas (id, sala, pessoa, periodo)
		VALUES ($1, 'verde', 'ana', '[2027-03-10 09:00-05, 2027-03-10 10:00-05)')`, idDoCancelar); err != nil {
		t.Fatal(err)
	}

	for _, r := range rotasComBanco {
		codigo, corpo := pedir(t, app, r.metodo, r.caminho, r.corpo, map[string]string{"X-Pessoa": "ana"})

		if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
			t.Errorf("%s %s: veio %d %s", r.metodo, r.caminho, codigo, corpo)
		}
	}
}

// Mede tempo: não corre ao lado dos outros testes.
func TestTodaRotaDa503EmMenosDe3sComOBancoTravado(t *testing.T) {
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.Encaminha)
	app := aplicacao(t, bancoteste.Abrir(t, intermediario.Endereco()), agoraPadrao)
	intermediario.Mudar(bancoteste.NaoResponde)
	// As conexões mudas caem antes de o banco fechar, senão ele espera a despedida de cada uma.
	defer intermediario.Mudar(bancoteste.Recusa)

	var todas sync.WaitGroup
	for _, r := range rotasComBanco {
		todas.Go(func() {
			comeco := time.Now()
			codigo, corpo := pedir(t, app, r.metodo, r.caminho, r.corpo, map[string]string{"X-Pessoa": "ana"})

			if demorou := time.Since(comeco); demorou >= 3*time.Second || codigo != http.StatusServiceUnavailable || corpo != indisponivel {
				t.Errorf("%s %s: veio %d %s em %s", r.metodo, r.caminho, codigo, corpo, demorou)
			}
		})
	}
	todas.Wait()
}
