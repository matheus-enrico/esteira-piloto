// Package rotas recebe os pedidos HTTP e devolve as respostas.
package rotas

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// Banco é o que as rotas precisam saber dele: se as migrações já entraram e se responde.
type Banco interface {
	Pronto() bool
	PingContext(ctx context.Context) error
}

// Novas devolve todas as rotas da aplicação.
func Novas(banco Banco, reservas Reservador) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /saude", saude(banco))
	mux.HandleFunc("POST /reservas", reservar(reservas))
	mux.HandleFunc("GET /reservas", listar(reservas))
	mux.HandleFunc("DELETE /reservas/{id}", cancelar(reservas))
	mux.HandleFunc("GET /salas/{sala}/livres", livres(reservas))
	return casca{mux}
}

// Servidor monta o servidor HTTP. Os prazos ficam em volta dos 2,5 s de cada pedido: ler cabeçalho e
// corpo cabe em 3 s (um corpo lento não prende o io.ReadAll), e escrever tem folga sobre o prazo da rota.
func Servidor(endereco string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              endereco,
		Handler:           h,
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       3 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
}

func saude(banco Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), prazoPedido)
		defer cancelar()
		if !corpoIgnorado(w, r) {
			return
		}
		// Antes de as migrações entrarem o banco pode responder ao ping, mas as rotas ainda dão 503.
		if !banco.Pronto() {
			responder(w, http.StatusServiceUnavailable, map[string]string{"erro": "serviço iniciando, tente de novo", "situacao": "iniciando"})
			return
		}
		// O erro já vem traduzido de internal/dados: só código, sem SQL nem endereço.
		if err := banco.PingContext(ctx); err != nil {
			slog.Error("banco não respondeu", "erro", err)
			responder(w, http.StatusServiceUnavailable, map[string]string{"erro": "banco não responde, tente de novo", "situacao": "sem banco"})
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
