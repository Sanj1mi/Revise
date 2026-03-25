package banking

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type BankingRepository interface {
	CreateAccount(ctx context.Context, userID uuid.UUID, iban, currency string) (*Account, error)
	GetAccountByUserID(ctx context.Context, userID uuid.UUID) (*Account, error)

	CreateCard(ctx context.Context, userID, accountID uuid.UUID, number, cvv string, expDate time.Time) (*Card, error)
	GetCardsByAccountID(ctx context.Context, accountID uuid.UUID) ([]Card, error)
	ToggleCardStatus(ctx context.Context, cardID uuid.UUID, isActive bool) error

	Transfer(ctx context.Context, userID, fromID, toID uuid.UUID, amount decimal.Decimal) error
	GetTransactionHistory(ctx context.Context, accountID uuid.UUID) ([]Transaction, error)
}
