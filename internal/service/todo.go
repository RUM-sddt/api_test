package service

import (
	"api_test/internal/domain"
	"context"
	"errors"
	"strings"
)

var ErrEmptyTitle = errors.New("title cannot be empty")
var ErrEmptyDescription = errors.New("description cannot be empty")
var ErrUpdate = errors.New("Error with update")
var ErrEmptyFields = errors.New("Fields is Empty")
var ErrEmptyId = errors.New("title cannot be empty")
var ErrPointer = errors.New("Pointer varible is invalid")
var ErrNotFound = errors.New("Todo not found")

type TodoService struct {
	repo domain.TodoRepository
}

func NewTodoService(repo domain.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) List(ctx context.Context) ([]domain.Todo, error) {
	return s.repo.GetAllTodos(ctx)
}

func (s *TodoService) Create(ctx context.Context, title string) (domain.Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return domain.Todo{}, ErrEmptyTitle
	}
	return s.repo.CreateTodo(ctx, domain.Todo{Title: title})
}
func (s *TodoService) Update(ctx context.Context, todo domain.Todo) (domain.Todo, error) {

	todo.Title, todo.Description = strings.TrimSpace(todo.Title), strings.TrimSpace(todo.Description)
	if todo.Title == "" && todo.Description == "" {
		return domain.Todo{}, ErrEmptyFields
	}

	return s.repo.PutTodo(ctx, todo)
}
func (s *TodoService) PatchUpdate(ctx context.Context, todo domain.TodoPointer) (domain.Todo, error) {
	if todo.Title == nil && todo.Description == nil && todo.Completed == nil {
		return domain.Todo{}, ErrPointer
	}
	if todo.Title != nil {
		trimmed := strings.TrimSpace(*todo.Title)
		if trimmed == "" {
			return domain.Todo{}, ErrEmptyTitle
		}
		*todo.Title = trimmed
	}
	if todo.Description != nil {
		trimmed := strings.TrimSpace(*todo.Description)
		if trimmed == "" {
			return domain.Todo{}, ErrEmptyDescription
		}
		*todo.Description = trimmed
	}
	return s.repo.PatchTodo(ctx, todo)
}

func (s *TodoService) Delete(ctx context.Context, id int) error {
	if id == 0 {
		return ErrEmptyId
	}

	return s.repo.Delete(ctx, id)
}
func (s *TodoService) GetByID(ctx context.Context, id int) (domain.Todo, error) {
	if id == 0 {
		return domain.Todo{}, ErrEmptyId
	}
	return s.repo.GetByID(ctx, id)
}
