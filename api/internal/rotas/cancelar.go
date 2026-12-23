package rotas

import (
	"context"
	"errors"
	"net/http"

	"app/internal/negocio"
)

func listar(reservas Reservador) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), prazoPedido)
		defer cancelar()
		pessoa, ok := pessoaSemCorpo(w, r)
		if !ok {
			return
		}
		lista, err := reservas.Listar(ctx, pessoa)
		if err != nil {
			responderFalha(w, err)
			return
		}
		saida := make([]saidaReserva, 0, len(lista))
		for _, reserva := range lista {
			saida = append(saida, paraSaida(reserva))
		}
		responder(w, http.StatusOK, saida)
	}
}

func cancelar(reservas Reservador) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), prazoPedido)
		defer cancelar()
		pessoa, ok := pessoaSemCorpo(w, r)
		if !ok {
			return
		}
		err := reservas.Cancelar(ctx, pessoa, r.PathValue("id"))
		switch {
		case err == nil:
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, negocio.ErrNaoEncontrada):
			responderErro(w, http.StatusNotFound, "reserva não encontrada")
		default:
			responderFalha(w, err)
		}
	}
}

// pessoaSemCorpo confere o X-Pessoa antes de olhar o corpo, como no POST, e depois recusa corpo grande.
func pessoaSemCorpo(w http.ResponseWriter, r *http.Request) (string, bool) {
	pessoa := umaPessoa(r.Header)
	if err := negocio.ValidarPessoa(pessoa); err != nil {
		responderFalha(w, err)
		return "", false
	}
	return pessoa, corpoIgnorado(w, r)
}

func paraSaida(r negocio.Reserva) saidaReserva {
	return saidaReserva{
		ID:     r.ID,
		Sala:   r.Sala,
		Inicio: r.Inicio.Format(formatoSaida),
		Fim:    r.Fim.Format(formatoSaida),
		Pessoa: r.Pessoa,
	}
}
