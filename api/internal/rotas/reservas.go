package rotas

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"app/internal/negocio"
)

const (
	corpoMax     = 4 << 10
	prazoPedido  = 2500 * time.Millisecond
	formatoSaida = time.RFC3339
)

// Reservador é o que a rota precisa das reservas.
type Reservador interface {
	Reservar(ctx context.Context, pessoa string, p negocio.Pedido) (negocio.Reserva, error)
}

type entradaReserva struct {
	Sala   string `json:"sala"`
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
}

type saidaReserva struct {
	ID     string `json:"id"`
	Sala   string `json:"sala"`
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
	Pessoa string `json:"pessoa"`
}

func reservar(reservas Reservador) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), prazoPedido)
		defer cancelar()
		var entrada entradaReserva
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMax)).Decode(&entrada); err != nil {
			var grande *http.MaxBytesError
			if errors.As(err, &grande) {
				responderErro(w, http.StatusRequestEntityTooLarge, "corpo maior que 4 KB")
				return
			}
			responderErro(w, http.StatusBadRequest, `corpo deve ser JSON com "sala", "inicio" e "fim"`)
			return
		}
		reserva, err := reservas.Reservar(ctx, r.Header.Get("X-Pessoa"),
			negocio.Pedido{Sala: entrada.Sala, Inicio: entrada.Inicio, Fim: entrada.Fim})
		if err != nil {
			responderFalha(w, err)
			return
		}
		responder(w, http.StatusCreated, saidaReserva{
			ID:     reserva.ID,
			Sala:   reserva.Sala,
			Inicio: reserva.Inicio.Format(formatoSaida),
			Fim:    reserva.Fim.Format(formatoSaida),
			Pessoa: reserva.Pessoa,
		})
	}
}

// responderFalha escolhe status e mensagem fixa pelo erro de negocio; o texto do erro nunca vai ao cliente.
func responderFalha(w http.ResponseWriter, err error) {
	var validacao negocio.ErrValidacao
	switch {
	case errors.As(err, &validacao):
		responderErro(w, http.StatusUnprocessableEntity, validacao.Regra)
	case errors.Is(err, negocio.ErrPessoaInvalida):
		responderErro(w, http.StatusUnauthorized,
			"cabeçalho X-Pessoa ausente ou inválido: use de 1 a 40 letras minúsculas, números ou hífen")
	case errors.Is(err, negocio.ErrNaoEncontrada):
		responderErro(w, http.StatusNotFound, "sala não encontrada")
	case errors.Is(err, negocio.ErrSobreposicao):
		responderErro(w, http.StatusConflict, "a sala já está reservada nesse horário")
	case errors.Is(err, negocio.ErrLimite):
		responderErro(w, http.StatusConflict, "você já tem 3 reservas futuras, o máximo permitido")
	case errors.Is(err, negocio.ErrIndisponivel):
		slog.Warn("reservar: banco indisponível", "erro", err)
		responderErro(w, http.StatusServiceUnavailable, "serviço indisponível, tente de novo")
	default:
		slog.Error("reservar falhou", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
	}
}
