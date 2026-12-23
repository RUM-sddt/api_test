package domain

import (
	"context"
)

type Todo struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}
type TodoPointer struct {
	ID          *int    `json:"id"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Completed   *bool   `json:"completed"`
}
type TodoRepository interface {
	CreateTodo(ctx context.Context, todo Todo) (Todo, error)
	GetAllTodos(ctx context.Context) ([]Todo, error)
	GetByID(ctx context.Context, id int) (Todo, error)
	PutTodo(ctx context.Context, todo Todo) (Todo, error)
	PatchTodo(ctx context.Context, todo TodoPointer) (Todo, error)
	Delete(ctx context.Context, id int) error
}
