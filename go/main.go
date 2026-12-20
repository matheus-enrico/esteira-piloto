// Servidor HTTP da aplicação.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"app/internal/rotas"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	servidor := &http.Server{
		Addr:              ":" + porta,
		Handler:           rotas.Novas(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(servidor.ListenAndServe())
}
