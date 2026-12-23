package rotas_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
	"app/internal/negocio"
	"app/internal/rotas"
)

var pessoasDoModelo = []string{"ana-1", "bia-2", "caio-3", "duda-4"}

// passo é um pedido sorteado; confere atualiza o modelo e devolve o que está errado, ou "".
type passo struct {
	metodo, caminho, corpo string
	cabecalhos             map[string]string
	confere                func(veio retorno) string
}

func TestSequenciasSorteadasRespondemComoOModelo(t *testing.T) {
	for grupo := range 3 { // cada grupo tem o seu banco e corre ao lado dos outros
		t.Run(fmt.Sprintf("grupo %d", grupo), func(t *testing.T) {
			t.Parallel()
			endereco := bancoteste.Endereco(t)
			banco, direto := bancoteste.Abrir(t, endereco), conectar(t, endereco)
			for range 25 {
				if _, err := direto.ExecContext(t.Context(), "DELETE FROM reservas; DELETE FROM chaves"); err != nil {
					t.Fatal(err)
				}
				rodarSequencia(t, banco, 80)
			}
		})
	}
}

func rodarSequencia(t *testing.T, b banco, passos int) {
	t.Helper()
	// Antes, na véspera e depois das mudanças de hora, e numa virada de mês.
	comeco := umDe(t, "2027-03-01T08:00", "2027-03-12T21:30", "2027-05-30T06:59", "2027-11-05T12:00")
	m := &modelo{agora: instante(comeco), chaves: map[[2]string]reservaCriada{}}
	app := rotas.Novas(b, negocio.NovasReservas(b, func() time.Time { return m.agora }))
	historia := "começa em " + comeco
	for range passos {
		if sortear(t, 8) == 0 {
			m.agora = sortearAvanco(t, m)
			historia += "\nrelógio em " + m.agora.Format(time.RFC3339)
		}
		p := sortearPasso(t, m)
		codigo, corpo := pedir(t, app, p.metodo, p.caminho, p.corpo, p.cabecalhos)
		historia += fmt.Sprintf("\n%s %s %s %v => %d %s", p.metodo, p.caminho, p.corpo, p.cabecalhos, codigo, corpo)
		if erro := p.confere(retorno{codigo, corpo}); erro != "" {
			t.Fatalf("%s\n%s", erro, historia)
		}
		for _, outra := range pessoasDoModelo {
			if outra != p.cabecalhos["X-Pessoa"] && strings.Contains(corpo, outra) {
				t.Fatalf("a resposta mostra %s\n%s", outra, historia)
			}
		}
	}
}

// sortearAvanco adianta o relógio alguns minutos ou até a beira do início de uma reserva: um segundo antes ou
// no instante exato.
func sortearAvanco(t *testing.T, m *modelo) time.Time {
	t.Helper()
	if futuras := m.futurasDe(umDe(t, pessoasDoModelo...)); len(futuras) > 0 && sortear(t, 2) == 0 {
		beira := instante(umDe(t, futuras...).Inicio).Add(-time.Duration(sortear(t, 2)) * time.Second)
		if beira.Sub(m.agora) < 24*time.Hour { // longe demais, o resto da sequência ficaria sem reservas
			return beira
		}
	}
	return m.agora.Add(time.Duration(entre(t, 1, 600)) * time.Minute)
}

func sortearPasso(t *testing.T, m *modelo) passo {
	t.Helper()
	pessoa := umDe(t, pessoasDoModelo...)
	soPessoa := map[string]string{"X-Pessoa": pessoa}
	sala := umDe(t, "azul", "azul", "verde", "verde", "amarela", salaQueNaoExiste)
	dia := somarDias(m.agora.Add(-5*time.Hour).Format(time.DateOnly), sortear(t, 4))
	switch sortear(t, 10) {
	case 0, 1:
		id := umDe(t, append(slices.Clone(m.ids), idQueNaoExiste)...)
		return passo{http.MethodDelete, "/reservas/" + id, "", soPessoa, func(veio retorno) string { return m.cancelar(pessoa, id, veio) }}
	case 2, 3:
		return passo{http.MethodGet, "/reservas", "", soPessoa, func(veio retorno) string { return m.listar(pessoa, veio) }}
	case 4, 5:
		return passo{http.MethodGet, "/salas/" + sala + "/livres?dia=" + dia, "", soPessoa,
			func(veio retorno) string { return m.livres(sala, dia, veio) }}
	}
	de := abreEmMinutos + quartoDeHora*sortear(t, 60)
	ate := min(de+quartoDeHora*entre(t, 1, 16), fechaEmMinutos)
	p := pedidoDeReserva{pessoa, umDe(t, "", "k1", "k2", "k3"), novoTrecho(sala, dia, de, ate)}
	if usada, ja := m.chaves[[2]string{p.Pessoa, p.Chave}]; ja && sortear(t, 4) > 0 {
		p.trecho = usada.trecho // a repetição do mesmo pedido
	}
	return passo{http.MethodPost, "/reservas", p.corpo(), p.cabecalhos(), func(veio retorno) string { return m.reservar(p, veio) }}
}
