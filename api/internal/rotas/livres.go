package rotas

import (
	"context"
	"net/http"
)

// saidaIntervalo só tem os horários: nada que diga quem reservou.
type saidaIntervalo struct {
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
}

func livres(reservas Reservador) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), prazoPedido)
		defer cancelar()
		pessoa, ok := pessoaSemCorpo(w, r)
		if !ok {
			return
		}
		lista, err := reservas.Livres(ctx, pessoa, r.PathValue("sala"), r.URL.Query().Get("dia"))
		if err != nil {
			responderFalha(w, err)
			return
		}
		saida := make([]saidaIntervalo, 0, len(lista))
		for _, i := range lista {
			saida = append(saida, saidaIntervalo{Inicio: i.Inicio.Format(formatoSaida), Fim: i.Fim.Format(formatoSaida)})
		}
		responder(w, http.StatusOK, saida)
	}
}
