package main

import (
	"autocrud/api/server"
	"autocrud/config"
	"autocrud/internal/infrastructure/postgres"
	"autocrud/internal/usecase/partservice"
	"log"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()
	log.Println(cfg)
	db := postgres.New(cfg.DSN)
	service := partservice.New(db)
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:*"}, // или конкретный порт
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	server.Listen(r, service)

}
