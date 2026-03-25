// Package auth WHY I NEED IT MAN (?-?)
package auth

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, us *User) error
	Get(ctx context.Context, userID uuid.UUID) (*User, error)
	GetByLogin(ctx context.Context, login string) (*User, error)
	GetAll(ctx context.Context) ([]User, error)
	Update(ctx context.Context, us *User) error
	Delete(ctx context.Context, userID uuid.UUID) error
}
