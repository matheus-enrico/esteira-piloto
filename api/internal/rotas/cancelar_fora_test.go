package rotas_test

import (
	"net/http"
	"testing"
	"time"

	"app/internal/dados"
	"app/internal/dados/bancoteste"
)

const idQueNaoExiste = "0b0e3c1a-4d2f-4c8e-9a6b-1f2e3d4c5b6a"

func TestListarECancelarAntesDaMigracaoDao503(t *testing.T) {
	log := gravarLog(t)
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.Recusa)
	app := aplicacao(t, abrirPor(t, intermediario.Endereco(), dados.Migracoes()), agoraPadrao)
	time.Sleep(1200 * time.Millisecond) // a migração tenta e falha mais de uma vez

	for _, rota := range []struct{ metodo, caminho string }{
		{http.MethodGet, "/reservas"},
		{http.MethodDelete, "/reservas/" + idQueNaoExiste},
	} {
		codigo, corpo := pedir(t, app, rota.metodo, rota.caminho, "", map[string]string{"X-Pessoa": pessoaVigiada})

		if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
			t.Fatalf("%s %s: %d %s", rota.metodo, rota.caminho, codigo, corpo)
		}
		semSQLNemPessoa(t, corpo, log.String())
	}
}

func TestConexaoCortadaAoListarOuCancelarDa503SemSQLNemPessoa(t *testing.T) {
	casos := []struct{ nome, corta, metodo, caminho string }{
		{"listar", "ORDER BY lower(periodo)", http.MethodGet, "/reservas"},
		{"apagar", "DELETE FROM reservas", http.MethodDelete, "/reservas/" + idQueNaoExiste},
		{"conferir a dona", "SELECT EXISTS (SELECT 1 FROM reservas", http.MethodDelete, "/reservas/" + idQueNaoExiste},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			log := gravarLog(t)
			intermediario := bancoteste.NovoIntermediario(t, bancoteste.Encaminha)
			app := aplicacao(t, bancoteste.Abrir(t, intermediario.Endereco()), agoraPadrao)
			intermediario.CortaAoVer(c.corta)

			codigo, corpo := pedir(t, app, c.metodo, c.caminho, "", map[string]string{"X-Pessoa": pessoaVigiada})

			if codigo != http.StatusServiceUnavailable || corpo != indisponivel {
				t.Fatalf("veio %d %s", codigo, corpo)
			}
			semSQLNemPessoa(t, corpo, log.String())
		})
	}
}
