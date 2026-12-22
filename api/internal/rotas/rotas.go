// Package rotas recebe os pedidos HTTP e devolve as respostas.
package rotas

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"app/internal/negocio"
)

// Novas devolve todas as rotas da aplicação.
func Novas(servico *negocio.Servico) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /saude", saude)
	r := recados{servico: servico}
	mux.HandleFunc("POST /recados", r.gravar)
	mux.HandleFunc("GET /recados", r.listar)
	return errosEmJSON(mux)
}

func saude(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, map[string]string{"situacao": "ok"})
}

func responder(w http.ResponseWriter, codigo int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Error("resposta não enviada", "erro", err)
	}
}
