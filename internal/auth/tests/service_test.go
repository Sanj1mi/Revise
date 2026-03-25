package tests

import (
	"context"
	"testing"
	"time"

	"revise/internal/auth"
	"revise/pkg/jwt"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

type repositoryMock struct {
	mock.Mock
}

func (m *repositoryMock) Create(ctx context.Context, u *auth.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *repositoryMock) GetByLogin(ctx context.Context, login string) (*auth.User, error) {
	args := m.Called(ctx, login)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auth.User), args.Error(1)
}

func (m *repositoryMock) Get(ctx context.Context, id uuid.UUID) (*auth.User, error) {
	return nil, nil
}

func (m *repositoryMock) Update(ctx context.Context, u *auth.User) error {
	return nil
}

func (m *repositoryMock) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *repositoryMock) GetAll(ctx context.Context) ([]auth.User, error) {
	return nil, nil
}

func TestSignUp_Success(t *testing.T) {
	repo := new(repositoryMock)
	ts := jwt.NewTokenService("test_secret")
	svc := auth.NewService(repo, ts, time.Hour)

	req := auth.SignUpRequest{
		Login:           "kaneki_ken",
		Password:        "ghoul123",
		PasswordConfirm: "ghoul123",
	}

	repo.On("Create", mock.Anything, mock.MatchedBy(func(u *auth.User) bool {
		return u.Login == req.Login && u.Role == "usr"
	})).Return(nil)

	err := svc.SignUp(context.Background(), req)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestSignUp_PasswordMismatch(t *testing.T) {
	svc := auth.NewService(nil, nil, time.Hour)
	req := auth.SignUpRequest{
		Login:           "nagachika",
		Password:        "123",
		PasswordConfirm: "321",
	}

	err := svc.SignUp(context.Background(), req)

	assert.ErrorIs(t, err, auth.ErrPasswordConfirm)
}

func TestSignIn_Success(t *testing.T) {
	repo := new(repositoryMock)
	secret := "tokyo_ghoul_secret"
	ts := jwt.NewTokenService(secret)
	svc := auth.NewService(repo, ts, time.Hour)

	login := "kaneki"
	password := "123456"

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	existingUser := &auth.User{
		ID:           uuid.New(),
		Login:        login,
		PasswordHash: string(hash),
		Role:         "usr",
	}

	repo.On("GetByLogin", mock.Anything, login).Return(existingUser, nil)

	token, err := svc.SignIn(context.Background(), login, password)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	repo.AssertExpectations(t)
}

func TestSignIn_InvalidPassword(t *testing.T) {
	repo := new(repositoryMock)
	svc := auth.NewService(repo, nil, time.Hour)

	login := "kaneki"
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct_pass"), bcrypt.DefaultCost)

	repo.On("GetByLogin", mock.Anything, login).Return(&auth.User{
		Login:        login,
		PasswordHash: string(hash),
	}, nil)

	_, err := svc.SignIn(context.Background(), login, "wrong_pass")

	assert.ErrorIs(t, err, auth.ErrInvalidCredentials)
}
