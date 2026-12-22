// Package rotas recebe os pedidos HTTP e devolve as respostas.
package rotas

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

// Banco é o que as rotas precisam saber dele: se responde.
type Banco interface {
	PingContext(ctx context.Context) error
}

// Novas devolve todas as rotas da aplicação.
func Novas(banco Banco, reservas Reservador) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /saude", saude(banco))
	mux.HandleFunc("POST /reservas", reservar(reservas))
	return mux
}

func saude(banco Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), prazoPedido)
		defer cancelar()
		// O erro já vem traduzido de internal/dados: só código, sem SQL nem endereço.
		if err := banco.PingContext(ctx); err != nil {
			slog.Error("banco não respondeu", "erro", err)
			responder(w, http.StatusServiceUnavailable, map[string]string{"situacao": "sem banco"})
			return
		}
		responder(w, http.StatusOK, map[string]string{"situacao": "ok"})
	}
}

func responder(w http.ResponseWriter, codigo int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Error("resposta não enviada", "erro", err)
	}
}

func responderErro(w http.ResponseWriter, codigo int, mensagem string) {
	responder(w, codigo, map[string]string{"erro": mensagem})
}
