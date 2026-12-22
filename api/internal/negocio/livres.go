package negocio

import (
	"context"
	"time"
)

// Intervalo é um trecho de tempo, sem dizer de quem é: livres não revela quem reservou.
type Intervalo struct {
	Inicio time.Time
	Fim    time.Time
}

const formatoDia = "2006-01-02"

// Livres devolve os intervalos livres da sala no dia, entre 07:00 e 22:00 de Nova York, em ordem.
// A sala fora do formato dá ErrNaoEncontrada sem consultar o banco, como a que não existe.
func (s *Reservas) Livres(ctx context.Context, pessoa, sala, dia string) ([]Intervalo, error) {
	if err := ValidarPessoa(pessoa); err != nil {
		return nil, err
	}
	if !formatoSala.MatchString(sala) {
		return nil, ErrNaoEncontrada
	}
	data, err := time.ParseInLocation(formatoDia, dia, Fuso)
	if err != nil {
		return nil, ErrValidacao{Regra: "dia deve estar no formato AAAA-MM-DD"}
	}
	// time.Date na hora local acerta o deslocamento até no dia da mudança de hora.
	janela := Intervalo{
		Inicio: time.Date(data.Year(), data.Month(), data.Day(), int(abre.Hours()), 0, 0, 0, Fuso),
		Fim:    time.Date(data.Year(), data.Month(), data.Day(), int(fecha.Hours()), 0, 0, 0, Fuso),
	}
	existe, ocupados, err := s.repo.OcupadosDaSala(ctx, sala, janela.Inicio, janela.Fim)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, ErrNaoEncontrada
	}
	return subtrair(janela, ocupados), nil
}

// subtrair tira da janela os trechos ocupados, que chegam em ordem de início. Trechos encostados ou
// sobrepostos não deixam intervalo vazio entre eles, e os livres saem já juntos.
func subtrair(janela Intervalo, ocupados []Intervalo) []Intervalo {
	livres := []Intervalo{}
	cursor := janela.Inicio
	for _, o := range ocupados {
		if o.Inicio.After(cursor) {
			livres = append(livres, Intervalo{Inicio: cursor, Fim: minimo(o.Inicio, janela.Fim)})
		}
		if o.Fim.After(cursor) {
			cursor = o.Fim
		}
		if !cursor.Before(janela.Fim) {
			break
		}
	}
	if cursor.Before(janela.Fim) {
		livres = append(livres, Intervalo{Inicio: cursor, Fim: janela.Fim})
	}
	for i := range livres {
		livres[i].Inicio, livres[i].Fim = livres[i].Inicio.In(Fuso), livres[i].Fim.In(Fuso)
	}
	return livres
}

func minimo(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
