// Package rotas recebe os pedidos HTTP e devolve as respostas.
package rotas

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Novas devolve todas as rotas da aplicação.
func Novas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /saude", saude)
	return mux
}

func saude(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	responder(w, http.StatusOK, map[string]string{"situacao": "ok"})
}

func responder(w http.ResponseWriter, codigo int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Error("resposta não enviada", "erro", err)
	}
}
