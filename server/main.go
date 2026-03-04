package main

import (
	"bitespeed-reconciliation/internal/db"
	"bitespeed-reconciliation/internal/handler"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load("../.env")
	portstring := os.Getenv("PORT")
	DB_url := os.Getenv("DB_URL")
	conn, err := pgxpool.New(context.Background(), DB_url)
	if err != nil {
		log.Fatal(err)
	}

	queries := db.New(conn)

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Post("/identify", handler.Identify(queries))

	log.Printf("Server running on : %s ", portstring)
	http.ListenAndServe(":"+portstring, r)
}
