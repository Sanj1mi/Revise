package auth

import "errors"

var (
	ErrUserAlreadyExists  = errors.New("current user already exists  (_-_)")
	ErrInvalidCredentials = errors.New("invalid login or pass (_-_)")
	ErrPasswordConfirm    = errors.New("password's dnt match (_-_)")
)
