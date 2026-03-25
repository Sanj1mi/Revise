package auth

type SignUpRequest struct {
	Login           string `json:"login" validate:"required,min=6"`
	Password        string `json:"password" validate:"required,min=6"`
	PasswordConfirm string `json:"password_confirm" validate:"required,min=6"`
}

type SignInRequest struct {
	Login    string `json:"login" validate:"required,min=6"`
	Password string `json:"password" validate:"required,min=6"`
}
