// Package negocio tem as regras da reserva de salas; não conhece HTTP nem banco.
package negocio

import (
	"context"
	"time"
)

// Relogio diz que horas são; vem do main.go para os testes poderem fixar a hora.
type Relogio func() time.Time

// Pedido é o que a pessoa pede, com os horários como chegaram, na hora de Nova York.
type Pedido struct {
	Sala   string
	Inicio string
	Fim    string
}

// Reserva é uma reserva gravada.
type Reserva struct {
	ID     string
	Sala   string
	Pessoa string
	Inicio time.Time
	Fim    time.Time
}

// Transacao é o que se faz dentro da trava da pessoa, numa transação só.
type Transacao interface {
	SalaExiste(ctx context.Context, sala string) (bool, error)
	ContarFuturas(ctx context.Context, pessoa string, agora time.Time) (int, error)
	TravarSala(ctx context.Context, sala string) error
	Inserir(ctx context.Context, r Reserva) (string, error)
}

// Repositorio abre a transação já com a trava da pessoa e faz commit se fn não der erro.
type Repositorio interface {
	NaTravaDaPessoa(ctx context.Context, pessoa string, fn func(tx Transacao) error) error
}

// Reservas faz as reservas.
type Reservas struct {
	repo    Repositorio
	relogio Relogio
}

// NovasReservas liga as reservas ao banco e ao relógio.
func NovasReservas(repo Repositorio, relogio Relogio) *Reservas {
	return &Reservas{repo: repo, relogio: relogio}
}

// Reservar grava a reserva se o pedido cumpre as regras.
// A ordem importa: só o formato antes da transação; as regras de tempo usam o "agora" lido depois da
// trava da pessoa; a sala é travada por último, depois de contar as futuras.
func (s *Reservas) Reservar(ctx context.Context, pessoa string, p Pedido) (Reserva, error) {
	r, err := lerPedido(pessoa, p)
	if err != nil {
		return Reserva{}, err
	}
	err = s.repo.NaTravaDaPessoa(ctx, pessoa, func(tx Transacao) error {
		agora := s.relogio()
		if err := conferirTempo(r.Inicio, r.Fim, agora); err != nil {
			return err
		}
		existe, err := tx.SalaExiste(ctx, r.Sala)
		if err != nil {
			return err
		}
		if !existe {
			return ErrNaoEncontrada
		}
		futuras, err := tx.ContarFuturas(ctx, pessoa, agora)
		if err != nil {
			return err
		}
		if futuras >= limiteFuturas {
			return ErrLimite
		}
		if err := tx.TravarSala(ctx, r.Sala); err != nil {
			return err
		}
		r.ID, err = tx.Inserir(ctx, r)
		return err
	})
	if err != nil {
		return Reserva{}, err
	}
	return r, nil
}

const limiteFuturas = 3

// ValidarPessoa confere o formato de quem pede.
func ValidarPessoa(pessoa string) error {
	if !formatoPessoa.MatchString(pessoa) {
		return ErrPessoaInvalida
	}
	return nil
}

// lerPedido confere só o formato, sem consultar nada.
func lerPedido(pessoa string, p Pedido) (Reserva, error) {
	if err := ValidarPessoa(pessoa); err != nil {
		return Reserva{}, err
	}
	if !formatoSala.MatchString(p.Sala) {
		return Reserva{}, ErrNaoEncontrada
	}
	inicio, err := lerHorario("inicio", p.Inicio)
	if err != nil {
		return Reserva{}, err
	}
	fim, err := lerHorario("fim", p.Fim)
	if err != nil {
		return Reserva{}, err
	}
	return Reserva{Sala: p.Sala, Pessoa: pessoa, Inicio: inicio, Fim: fim}, nil
}
