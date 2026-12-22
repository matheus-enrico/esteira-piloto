package negocio

import "time"

const (
	grade         = 15 * time.Minute
	duracaoMinima = 15 * time.Minute
	duracaoMaxima = 4 * time.Hour
	abre          = 7 * time.Hour
	fecha         = 22 * time.Hour
	diasAFrente   = 90
)

// Mensagens das regras de tempo, uma por regra, para a pessoa saber o que corrigir.
const (
	regraGrade        = "inicio e fim devem cair em múltiplos de 15 minutos (:00, :15, :30, :45)"
	regraMesmoDia     = "inicio e fim devem ser no mesmo dia"
	regraHorario      = "a reserva deve ficar entre 07:00 e 22:00"
	regraCurta        = "a reserva deve durar pelo menos 15 minutos"
	regraLonga        = "a reserva deve durar no máximo 4 horas"
	regraAntesDeAgora = "a reserva não pode começar no passado"
	regraDistante     = "a reserva pode ser feita até 90 dias à frente"
)

// conferirTempo aplica as regras na ordem e devolve a primeira que falha. inicio e fim estão em Fuso.
func conferirTempo(inicio, fim, agora time.Time) error {
	regras := []struct {
		falha bool
		regra string
	}{
		{inicio.Truncate(grade) != inicio || fim.Truncate(grade) != fim, regraGrade},
		{!mesmoDia(inicio, fim), regraMesmoDia},
		{desdeMeiaNoite(inicio) < abre || desdeMeiaNoite(fim) > fecha, regraHorario},
		{fim.Sub(inicio) < duracaoMinima, regraCurta},
		{fim.Sub(inicio) > duracaoMaxima, regraLonga},
		{!inicio.After(agora), regraAntesDeAgora},
		{!inicio.Before(primeiroDiaProibido(agora)), regraDistante},
	}
	for _, r := range regras {
		if r.falha {
			return ErrValidacao{Regra: r.regra}
		}
	}
	return nil
}

// primeiroDiaProibido conta por dia do calendário: hoje mais 90 dias ainda vale o dia inteiro.
func primeiroDiaProibido(agora time.Time) time.Time {
	a, m, d := agora.In(Fuso).Date()
	return time.Date(a, m, d+diasAFrente+1, 0, 0, 0, 0, Fuso)
}

func mesmoDia(a, b time.Time) bool {
	ad, am, aa := a.Date()
	bd, bm, ba := b.Date()
	return ad == bd && am == bm && aa == ba
}

// desdeMeiaNoite conta pelo relógio da parede: no dia da mudança de horário a conta absoluta erraria.
func desdeMeiaNoite(t time.Time) time.Duration {
	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute
}
