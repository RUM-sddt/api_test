package repository

import (
	"api_test/internal/domain"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const connString = "postgres://postgres:pass@172.24.106.78:5432/postgres?sslmode=disable"

type PostgresRepository struct {
	pool *pgxpool.Pool
}

var ErrNotFound = errors.New("Todo not found")

func (r *PostgresRepository) Close() {
	r.pool.Close()
}

func NewPostgresRepository(connString string) (*PostgresRepository, error) {
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, err
	}
	return &PostgresRepository{pool: pool}, nil
}
func (r *PostgresRepository) CreateTodo(ctx context.Context, todo domain.Todo) (domain.Todo, error) {
	var output domain.Todo
	err := r.pool.QueryRow(ctx, "INSERT INTO api_json (title,description,completed) VALUES($1,$2,$3) RETURNING id", todo.Title, todo.Description, todo.Completed).Scan(&output.ID)
	if err != nil {
		return domain.Todo{}, err
	}
	output.Title = todo.Title
	output.Description = todo.Description
	output.Completed = todo.Completed
	return output, nil
}
func (r *PostgresRepository) GetAllTodos(ctx context.Context) ([]domain.Todo, error) {
	var todos []domain.Todo
	var todo domain.Todo
	rows, err := r.pool.Query(ctx, "SELECT id,title,description,completed FROM api_json")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed); err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return todos, nil
}
func (r *PostgresRepository) GetByID(ctx context.Context, id int) (domain.Todo, error) {
	var todo domain.Todo
	err := r.pool.QueryRow(ctx, "SELECT id,title,description,completed FROM api_json WHERE id= $1", id).Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Todo{}, ErrNotFound
		}
		return domain.Todo{}, err
	}

	return todo, nil
}
func (r *PostgresRepository) PutTodo(ctx context.Context, todo domain.Todo) (domain.Todo, error) {
	var output domain.Todo
	err := r.pool.QueryRow(ctx, "UPDATE api_json SET title = $1, description = $2, completed = $3 WHERE id = $4 RETURNING id,title,description,completed;", todo.Title, todo.Description, todo.Completed, todo.ID).Scan(&output.ID, &output.Title, &output.Description, &output.Completed)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Todo{}, ErrNotFound
		}
		return domain.Todo{}, err
	}
	return output, nil
}
func (r *PostgresRepository) PatchTodo(ctx context.Context, todo domain.TodoPointer) (domain.Todo, error) {
	var output domain.Todo
	err := r.pool.QueryRow(ctx, "UPDATE api_json SET title = COALESCE($1,title), description = COALESCE($2,description), completed = COALESCE($3,completed) WHERE id = $4 RETURNING id,title,description,completed;", todo.Title, todo.Description, todo.Completed, todo.ID).Scan(&output.ID, &output.Title, &output.Description, &output.Completed)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Todo{}, ErrNotFound
		}
		return domain.Todo{}, err
	}
	return output, nil
}
func (r *PostgresRepository) Delete(ctx context.Context, id int) error {
	rows, err := r.pool.Exec(ctx, "DELETE FROM api_json WHERE id=$1", id)
	if err != nil {
		return err
	}
	if rows.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
