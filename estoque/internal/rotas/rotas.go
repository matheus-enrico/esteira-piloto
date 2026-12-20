// Package rotas recebe os pedidos HTTP e devolve as respostas.
package rotas

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"app/internal/negocio"
)

// Banco é o que as rotas precisam saber dele: se responde.
type Banco interface {
	PingContext(ctx context.Context) error
}

// Novas devolve todas as rotas da aplicação.
func Novas(banco Banco, estoque *negocio.Estoque) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /saude", saude(banco))
	mux.HandleFunc("POST /produtos", criarProduto(estoque))
	mux.HandleFunc("GET /produtos/{id}", consultarProduto(estoque))
	return mux
}

func saude(banco Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := banco.PingContext(r.Context()); err != nil {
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
