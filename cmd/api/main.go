package main

import (
	"api_test/internal/handler"
	"api_test/internal/repository"
	"api_test/internal/service"
	"log"
	"net/http"
	"os"
)

func main() {
	connString := os.Getenv("DB_CONN")
	if connString == "" {
		connString = "postgres://postgres:pass@172.24.106.78:5432/postgres?sslmode=disable"
	}
	repo, err := repository.NewPostgresRepository(connString)
	if err != nil {
		log.Fatal(err)
	}
	svc := service.NewTodoService(repo)
	h := handler.NewTodoHandler(svc)

	http.HandleFunc("GET /todos", h.List)
	http.HandleFunc("GET /todos/{id}", h.GetById)
	http.HandleFunc("POST /todos", h.Create)
	http.HandleFunc("PUT /todos/{id}", h.Update)
	http.HandleFunc("DELETE /todos/{id}", h.Delete)
	http.HandleFunc("PATCH /todos/{id}", h.Patch)

	defer repo.Close()

	log.Println("Сервер запущен на порту хахалала на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
