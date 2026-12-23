package rotas_test

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"testing"
	"time"
)

// Os testes com "Sorteado" no nome usam crypto/rand, que não tem semente: quando falham, mostram o caso
// inteiro, que basta para repetir.

func sortear(t *testing.T, n int64) int {
	t.Helper()
	v, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		t.Fatal(err)
	}
	return int(v.Int64())
}

// entre sorteia um número de de a ate, incluídos os dois.
func entre(t *testing.T, de, ate int) int {
	t.Helper()
	return de + sortear(t, int64(ate-de+1))
}

func umDe[T any](t *testing.T, opcoes ...T) T {
	t.Helper()
	return opcoes[sortear(t, int64(len(opcoes)))]
}

func letras(t *testing.T, n int) string {
	t.Helper()
	texto := make([]byte, n)
	for i := range texto {
		texto[i] = "abcdefghijklmnopqrstuvwxyz"[sortear(t, 26)]
	}
	return string(texto)
}

// trecho é um pedaço do dia numa sala, com os horários no formato do pedido, na hora de Nova York. Nesse
// formato, a ordem do texto é a ordem do tempo.
type trecho struct{ Sala, Inicio, Fim string }

// novoTrecho recebe os horários em minutos desde a meia-noite.
func novoTrecho(sala, dia string, de, ate int) trecho {
	return trecho{sala, dia + "T" + relogioDe(de), dia + "T" + relogioDe(ate)}
}

func relogioDe(minutos int) string { return fmt.Sprintf("%02d:%02d", minutos/60, minutos%60) }

func (a trecho) corpo() string {
	return `{"sala":"` + a.Sala + `","inicio":"` + a.Inicio + `","fim":"` + a.Fim + `"}`
}

func (a trecho) colide(b trecho) bool {
	return a.Sala == b.Sala && a.Inicio < b.Fim && b.Inicio < a.Fim
}

// trechosSeparados sorteia trechos que nunca colidem: cada um fica dentro de uma hora que só ele usa.
type trechosSeparados map[string]bool

func (usados trechosSeparados) sortear(t *testing.T) trecho {
	t.Helper()
	for {
		sala, dia, hora := umDe(t, "azul", "verde", "amarela"), somarDias("2027-03-02", sortear(t, 80)), entre(t, 7, 21)
		vaga := fmt.Sprint(sala, dia, hora)
		if usados[vaga] {
			continue
		}
		usados[vaga] = true
		de := sortear(t, 4)
		return novoTrecho(sala, dia, hora*60+15*de, hora*60+15*entre(t, de+1, 4))
	}
}

func somarDias(dia string, n int) string {
	data, err := time.Parse(time.DateOnly, dia)
	if err != nil {
		panic(err) // o dia é do próprio teste
	}
	return data.AddDate(0, 0, n).Format(time.DateOnly)
}

// comFuso põe o deslocamento de Nova York no horário, como a resposta traz. As mudanças de hora estão à
// mão, para a conta do teste não ser a do código: valem de 08/11/2026 a 11/03/2028.
func comFuso(horario string) string {
	if horario >= "2027-03-14T02:00" && horario < "2027-11-07T02:00" {
		return horario + ":00-04:00"
	}
	return horario + ":00-05:00"
}

func instante(horario string) time.Time {
	quando, err := time.Parse(time.RFC3339, comFuso(horario))
	if err != nil {
		panic(err) // o horário é do próprio teste
	}
	return quando
}
