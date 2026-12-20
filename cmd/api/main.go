package main

import (
	"api_test/internal/handler"
	"api_test/internal/repository"
	"api_test/internal/service"
	"log"
	"net/http"
)

const connString = "postgres://postgres:pass@172.24.106.78:5432/postgres?sslmode=disable"

func main() {

	repo, err := repository.NewPostgresRepository(connString)
	if err != nil {
		log.Fatal(err)
	}
	svc := service.NewTodoService(repo)
	h := handler.NewTodoHandler(svc)

	http.HandleFunc("GET /todos", h.List)
	http.HandleFunc("POST /todos", h.Create)
	http.HandleFunc("PUT /todos/{id}", h.Update)
	http.HandleFunc("DELETE /todos/{id}", h.Delete)
	defer repo.Close()

	log.Println("Сервер запущен на порту хахалала на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
