// Servidor HTTP da aplicação.
package main

import (
	"context"
	"log"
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
	log.Fatal(rotas.Servidor(":"+porta, rotas.Novas(banco, reservas)).ListenAndServe())
}
