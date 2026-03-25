package banking

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateAccountRequest struct {
	Currency string `json:"currency" validate:"required,len=3"`
}

type TransferRequest struct {
	FromAccountID uuid.UUID       `json:"from_account_id" validate:"required"`
	ToAccountID   uuid.UUID       `json:"to_account_id" validate:"required"`
	Amount        decimal.Decimal `json:"amount" validate:"required,gt=0"`
}

type CreateCardRequest struct {
	AccountID uuid.UUID `json:"account_id" validate:"required"`
}

type AccountResponse struct {
	ID        uuid.UUID       `json:"id"`
	IBAN      string          `json:"iban"`
	Balance   decimal.Decimal `json:"balance"`
	Currency  string          `json:"currency"`
	CreatedAt string          `json:"created_at"`
}

type CardResponse struct {
	ID       uuid.UUID `json:"id"`
	Number   string    `json:"number"`
	ExpDate  string    `json:"exp_date"`
	IsActive bool      `json:"is_active"`
}

type UserBankingProfile struct {
	Account AccountResponse `json:"account"`
	Cards   []CardResponse  `json:"cards"`
}
