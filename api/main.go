// Servidor HTTP da aplicação.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
	_ "time/tzdata" // o fuso de Nova York não pode depender do sistema onde roda

	"app/internal/dados"
	"app/internal/negocio"
	"app/internal/rotas"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	// Abrir não espera o banco: o servidor sobe e responde 503 até as migrações entrarem.
	banco, err := dados.Abrir(context.Background(), os.Getenv("DATABASE_URL"), dados.Migracoes())
	if err != nil {
		log.Fatal(err)
	}
	reservas := negocio.NovasReservas(banco, time.Now)
	servidor := &http.Server{
		Addr:              ":" + porta,
		Handler:           rotas.Novas(banco, reservas),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(servidor.ListenAndServe())
}
