// Servidor HTTP da aplicação.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"app/internal/dados"
	"app/internal/negocio"
	"app/internal/rotas"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	banco, err := dados.Abrir(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	servidor := &http.Server{
		Addr:              ":" + porta,
		Handler:           rotas.Novas(banco, negocio.NovoEstoque(dados.NovosProdutos(banco))),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(servidor.ListenAndServe())
}
