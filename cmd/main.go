package main

import (
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"log"
	"net/http"
	"todo-api/internal/db/sqlite"
	"todo-api/internal/handlers"
)

func main() {
	DB, err := sqlite.InitDB()
	if err != nil {
		log.Fatalf("Error initializing DB: %v", err)
	}
	defer DB.Close()
	router := chi.NewRouter()
	fmt.Println("Initializing Router")

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Get("/tasks", handlers.GetAllHandler)
	router.Post("/tasks", handlers.PostTask)
	router.Delete("/tasks", handlers.DelHandler)

	fmt.Println("Listening on port 8080")
	http.ListenAndServe(":8080", router)
}
