package auth

import (
	"context"
	"time"

	"revise/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo          Repository
	tokenService  *jwt.TokenService
	tokenDuration time.Duration
}

func NewService(repo Repository, ts *jwt.TokenService, duration time.Duration) *Service {
	return &Service{
		repo:          repo,
		tokenService:  ts,
		tokenDuration: duration,
	}
}

func (s *Service) SignUp(ctx context.Context, req SignUpRequest) error {
	if req.Password != req.PasswordConfirm {
		return ErrPasswordConfirm
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.PasswordConfirm), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &User{
		Login:        req.Login,
		PasswordHash: string(hash),
		Role:         "usr",
	}

	return s.repo.Create(ctx, user)
}

func (s *Service) SignIn(ctx context.Context, login, password string) (string, error) {
	user, err := s.repo.GetByLogin(ctx, login)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", ErrInvalidCredentials
	}

	return s.tokenService.Generate(user.ID, user.Role, s.tokenDuration)
}
