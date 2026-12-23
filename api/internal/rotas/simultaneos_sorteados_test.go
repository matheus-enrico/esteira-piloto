package rotas_test

import (
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"app/internal/dados/bancoteste"
)

const (
	erroHorario = `{"erro":"a sala já está reservada nesse horário"}`
	erroLimite  = `{"erro":"você já tem 3 reservas futuras, o máximo permitido"}`
	erroChave   = `{"erro":"essa Chave-Pedido já foi usada num pedido diferente: use outra chave para um pedido novo"}`
	rodadas     = 12
)

func TestReservasSimultaneasSorteadasNuncaSeSobrepoem(t *testing.T) {
	t.Parallel()
	endereco := bancoteste.Endereco(t)
	servidor, direto := servir(t, bancoteste.Abrir(t, endereco)), conectar(t, endereco)
	for rodada := range rodadas {
		dia := somarDias("2027-03-02", rodada)
		var pedidos []pedidoDeReserva
		for i := range 100 {
			de := 7*60 + 15*sortear(t, 44) // até 17:45, para as 4 h caberem no dia
			pedidos = append(pedidos, pedidoDeReserva{Pessoa: fmt.Sprintf("r%d-p%d", rodada, i),
				trecho: novoTrecho(umDe(t, "azul", "verde", "amarela"), dia, de, de+15*entre(t, 1, 16))})
		}

		retornos := dispararReservas(t, servidor, pedidos)

		if erro := conferirSemSobreposicao(pedidos, retornos, gravadasNoDia(t, direto, dia)); erro != "" {
			t.Fatalf("rodada %d: %s\n%s", rodada, erro, mostrar(pedidos, retornos))
		}
	}
}

func gravadasNoDia(t *testing.T, direto *sql.DB, dia string) []trecho {
	t.Helper()
	linhas, err := direto.QueryContext(t.Context(), `
		SELECT sala, to_char(de, 'YYYY-MM-DD"T"HH24:MI'), to_char(ate, 'YYYY-MM-DD"T"HH24:MI')
		FROM (SELECT sala, lower(periodo) AT TIME ZONE 'America/New_York' AS de,
		             upper(periodo) AT TIME ZONE 'America/New_York' AS ate FROM reservas) r
		WHERE de::date = $1::date`, dia)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = linhas.Close() }()
	var gravadas []trecho
	for linhas.Next() {
		var g trecho
		if err := linhas.Scan(&g.Sala, &g.Inicio, &g.Fim); err != nil {
			t.Fatal(err)
		}
		gravadas = append(gravadas, g)
	}
	if err := linhas.Err(); err != nil {
		t.Fatal(err)
	}
	return gravadas
}

// conferirSemSobreposicao devolve o que está errado, ou "": o gravado é o que teve 201, nada gravado se
// sobrepõe e só foi recusado o que colide com algo gravado.
func conferirSemSobreposicao(pedidos []pedidoDeReserva, retornos []retorno, gravadas []trecho) string {
	for i, a := range gravadas {
		if j := slices.IndexFunc(gravadas[:i], a.colide); j >= 0 {
			return fmt.Sprintf("gravadas sobrepostas: %+v e %+v", a, gravadas[j])
		}
	}
	if aceitas := contarCodigos(retornos)[http.StatusCreated]; aceitas != len(gravadas) {
		return fmt.Sprintf("%d respostas 201 e %d gravadas", aceitas, len(gravadas))
	}
	for i, p := range pedidos {
		aceita := retornos[i].Codigo == http.StatusCreated && slices.Contains(gravadas, p.trecho)
		recusada := retornos[i] == retorno{http.StatusConflict, erroHorario} && slices.ContainsFunc(gravadas, p.colide)
		if !aceita && !recusada {
			return fmt.Sprintf("%+v deu %+v; gravadas: %+v", p, retornos[i], gravadas)
		}
	}
	return ""
}

func TestPedidosSimultaneosSorteadosNuncaPassamDeTresFuturasPorPessoa(t *testing.T) {
	t.Parallel()
	servidor, separados := servidorDeTeste(t), trechosSeparados{}
	for rodada := range rodadas {
		var pedidos []pedidoDeReserva
		for p := range entre(t, 1, 10) {
			for range entre(t, 1, 10) {
				pedidos = append(pedidos, pedidoDeReserva{Pessoa: fmt.Sprintf("r%d-p%d", rodada, p), trecho: separados.sortear(t)})
			}
		}

		retornos := dispararReservas(t, servidor, pedidos)

		pedidas := map[string]int{}
		for _, p := range pedidos {
			pedidas[p.Pessoa]++
		}
		for pessoa, n := range pedidas {
			_, lista, _ := listarComo(t, servidor.Config.Handler, pessoa)
			if aceitas, erro := aceitasDe(pessoa, pedidos, retornos); erro != "" || aceitas != min(3, n) || len(lista) != min(3, n) {
				t.Fatalf("rodada %d: %s pediu %d, teve %d aceitas e tem %d gravadas; %s\n%s",
					rodada, pessoa, n, aceitas, len(lista), erro, mostrar(pedidos, retornos))
			}
		}
	}
}

// aceitasDe conta os 201 da pessoa; o resto tem de ser a recusa pelo limite, porque nenhum horário colide.
func aceitasDe(pessoa string, pedidos []pedidoDeReserva, retornos []retorno) (int, string) {
	aceitas := 0
	for i, p := range pedidos {
		switch {
		case p.Pessoa != pessoa:
		case retornos[i].Codigo == http.StatusCreated:
			aceitas++
		case retornos[i] != retorno{http.StatusConflict, erroLimite}:
			return aceitas, fmt.Sprintf("%+v deu %+v", p, retornos[i])
		}
	}
	return aceitas, ""
}

func TestRepeticoesSimultaneasSorteadasComChaveCriamUmaReservaSo(t *testing.T) {
	t.Parallel()
	servidor, separados := servidorDeTeste(t), trechosSeparados{}
	for rodada := range rodadas {
		pedidos, chaves := sortearRepeticoes(t, rodada, separados)

		retornos := dispararReservas(t, servidor, pedidos)

		if erro := conferirRepeticoes(pedidos, retornos); erro != "" {
			t.Fatalf("rodada %d: %s\n%s", rodada, erro, mostrar(pedidos, retornos))
		}
		for pessoa, n := range chaves {
			if _, lista, texto := listarComo(t, servidor.Config.Handler, pessoa); len(lista) != n {
				t.Fatalf("rodada %d: %s usou %d chaves e tem %s\n%s", rodada, pessoa, n, texto, mostrar(pedidos, retornos))
			}
		}
	}
}

// sortearRepeticoes dá até 3 chaves a cada pessoa, para o limite de futuras não entrar na conta, com as
// mesmas chaves em pessoas diferentes; cada chave vem com 1 a 3 conteúdos, cada um repetido até 8 vezes.
// Devolve também quantas chaves cada pessoa usou.
func sortearRepeticoes(t *testing.T, rodada int, separados trechosSeparados) ([]pedidoDeReserva, map[string]int) {
	t.Helper()
	var pedidos []pedidoDeReserva
	chaves := map[string]int{}
	for p := range entre(t, 1, 4) {
		pessoa := fmt.Sprintf("r%d-p%d", rodada, p)
		chaves[pessoa] = entre(t, 1, 3)
		for c := range chaves[pessoa] {
			for range entre(t, 1, 3) {
				pedido := pedidoDeReserva{pessoa, fmt.Sprintf("k%d", c), separados.sortear(t)}
				pedidos = append(pedidos, slices.Repeat([]pedidoDeReserva{pedido}, entre(t, 1, 8))...)
			}
		}
	}
	return pedidos, chaves
}

// conferirRepeticoes devolve o que está errado, ou "": por pessoa e chave, um conteúdo só é aceito, com
// respostas iguais em todas as repetições, e os outros conteúdos dão 422.
func conferirRepeticoes(pedidos []pedidoDeReserva, retornos []retorno) string {
	type dono struct{ pessoa, chave string }
	type aceito struct {
		trecho trecho
		corpo  string
	}
	aceitos := map[dono]aceito{}
	for i, p := range pedidos {
		if retornos[i].Codigo != http.StatusCreated {
			continue
		}
		primeiro, ja := aceitos[dono{p.Pessoa, p.Chave}]
		if este := (aceito{p.trecho, retornos[i].Corpo}); !ja {
			aceitos[dono{p.Pessoa, p.Chave}] = este
		} else if este != primeiro {
			return fmt.Sprintf("%s com a chave %s teve duas respostas: %+v e %+v", p.Pessoa, p.Chave, primeiro, este)
		}
	}
	for i, p := range pedidos {
		vencedor, ha := aceitos[dono{p.Pessoa, p.Chave}]
		esperado := retorno{http.StatusUnprocessableEntity, erroChave}
		if p.trecho == vencedor.trecho {
			esperado = retorno{http.StatusCreated, vencedor.corpo}
		}
		if !ha || retornos[i] != esperado {
			return fmt.Sprintf("%+v deu %+v, esperava %+v", p, retornos[i], esperado)
		}
	}
	return ""
}
