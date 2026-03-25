package auth

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type posgresRepo struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) Repository {
	return &posgresRepo{db: db}
}

func (r *posgresRepo) Create(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (login, password_hash, role)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query, user.Login, user.PasswordHash, user.Role).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return err
	}

	return err
}

func (r *posgresRepo) Get(ctx context.Context, userID uuid.UUID) (*User, error) {
	var user User
	err := r.db.GetContext(ctx, &user, "SELECT id, login, password_hash, role, created_at FROM users WHERE id = $1", userID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *posgresRepo) GetAll(ctx context.Context) ([]User, error) {
	var users []User
	query := `SELECT id, login, password_hash, role, created_at FROM users`

	err := r.db.GetContext(ctx, &users, query)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *posgresRepo) GetByLogin(ctx context.Context, login string) (*User, error) {
	var user User
	query := `SELECT id, login, password_hash, created_at, role, created_at FROM users WHERE login = $1`

	err := r.db.GetContext(ctx, &user, query, login)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *posgresRepo) Update(ctx context.Context, us *User) error {
	query := `UPDATE users SET login = :login, role = :role WHERE id = :id`

	_, err := r.db.NamedExecContext(ctx, query, us)
	return err
}

func (r *posgresRepo) Delete(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}
