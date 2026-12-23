// Package negocio tem as regras da reserva de salas; não conhece HTTP nem banco.
package negocio

import (
	"context"
	"time"
)

// Relogio diz que horas são; vem do main.go para os testes poderem fixar a hora.
type Relogio func() time.Time

// Pedido é o que a pessoa pede, com os horários como chegaram, na hora de Nova York.
// Com TemChave, Chave é a Chave-Pedido: repetir o pedido com ela devolve a mesma reserva.
type Pedido struct {
	Sala     string
	Inicio   string
	Fim      string
	Chave    string
	TemChave bool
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
	// BuscarChave diz se a pessoa já usou a chave e, se usou, o que ficou guardado.
	BuscarChave(ctx context.Context, pessoa, chave string) (ChaveGuardada, bool, error)
	GravarChave(ctx context.Context, pessoa, chave string, g ChaveGuardada) error
}

// Repositorio guarda as reservas. NaTravaDaPessoa abre a transação já com a trava da pessoa e faz commit
// se fn não der erro; o resto não pega trava. Toda busca filtra pela pessoa: a reserva alheia não aparece.
type Repositorio interface {
	NaTravaDaPessoa(ctx context.Context, pessoa string, fn func(tx Transacao) error) error
	// ListarFuturas devolve as reservas que começam depois de agora, em ordem de início.
	ListarFuturas(ctx context.Context, pessoa string, agora time.Time) ([]Reserva, error)
	// ApagarFutura apaga a reserva se ela é da pessoa e começa depois de agora; diz se apagou.
	ApagarFutura(ctx context.Context, pessoa, id string, agora time.Time) (bool, error)
	// ExisteDaPessoa diz se a reserva existe e é da pessoa.
	ExisteDaPessoa(ctx context.Context, pessoa, id string) (bool, error)
	// OcupadosDaSala diz se a sala existe e devolve, em ordem, os trechos reservados nela que tocam
	// [inicio, fim). Sem pessoa: quem pede os livres não pode saber quem reservou.
	OcupadosDaSala(ctx context.Context, sala string, inicio, fim time.Time) (bool, []Intervalo, error)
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
// A ordem importa: só o formato antes da transação; a chave é olhada antes das regras de tempo, para o
// retry de um pedido já gravado não cair nelas; as regras de tempo usam o "agora" lido depois da trava
// da pessoa; a sala é travada por último, depois de contar as futuras.
func (s *Reservas) Reservar(ctx context.Context, pessoa string, p Pedido) (Reserva, error) {
	r, err := lerPedido(pessoa, p)
	if err != nil {
		return Reserva{}, err
	}
	resumo := resumir(r)
	err = s.repo.NaTravaDaPessoa(ctx, pessoa, func(tx Transacao) error {
		if p.TemChave {
			guardada, achou, err := tx.BuscarChave(ctx, pessoa, p.Chave)
			if err != nil {
				return err
			}
			if achou {
				r, err = respostaGuardada(guardada, resumo)
				return err
			}
		}
		if err := s.criar(ctx, tx, &r); err != nil {
			return err
		}
		if !p.TemChave {
			return nil
		}
		return tx.GravarChave(ctx, pessoa, p.Chave, ChaveGuardada{Resumo: resumo, Reserva: r})
	})
	if err != nil {
		return Reserva{}, err
	}
	return r, nil
}

// criar aplica as regras e insere a reserva, preenchendo o ID.
func (s *Reservas) criar(ctx context.Context, tx Transacao, r *Reserva) error {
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
	futuras, err := tx.ContarFuturas(ctx, r.Pessoa, agora)
	if err != nil {
		return err
	}
	if futuras >= limiteFuturas {
		return ErrLimite
	}
	if err := tx.TravarSala(ctx, r.Sala); err != nil {
		return err
	}
	r.ID, err = tx.Inserir(ctx, *r)
	return err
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
	if p.TemChave {
		if err := validarChave(p.Chave); err != nil {
			return Reserva{}, err
		}
	}
	// Campo ausente, null ou vazio chega como "": é pedido incompleto (422), não sala inexistente (404).
	if p.Sala == "" {
		return Reserva{}, ErrValidacao{Regra: `falta o campo "sala": informe o nome da sala em texto`}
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
