// Package banking ... I HATE LSP WARNING'S (_-_)
package banking

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// IBAN const values (bank, purpose of openning)
type IBAN struct {
	CountryCode   string // BY, RU,LT...
	CheckDigigts  string // total sum
	BankCode      string // ID of Bank
	AccountNumber string // tail(^^)
}

func NewGeneratedIBAN(country string) IBAN {
	(time.Now().UnixNano())

	return IBAN{
		CountryCode:   country,
		CheckDigigts:  fmt.Sprintf("%02d", rand.Intn(99)),
		BankCode:      "TNKF",
		AccountNumber: fmt.Sprintf("3012%12d", rand.Intn(1e12)),
	}
}

func (i IBAN) String() string {
	return i.CountryCode + i.CheckDigigts + i.BankCode + i.AccountNumber
}

// Card Num - 16 numbers
type Card struct {
	ID        uuid.UUID `db:"id" json:"id"`
	AccountID uuid.UUID `db:"account_id" json:"account_id"`
	Number    string    `db:"number" json:"number"`
	CVV       string    `db:"cvv" json:"-"`
	ExpDate   time.Time `db:"exp_date" json:"exp_date"`
	IsActive  bool      `db:"is_active" json:"is_active"`
}

type Account struct {
	ID        uuid.UUID       `db:"id" json:"id"`
	UserID    uuid.UUID       `db:"user_id" json:"user_id"`
	IBAN      string          `db:"iban" json:"iban"`
	Balance   decimal.Decimal `db:"balance" json:"balance"`
	Currency  string          `db:"currency" json:"currency"`
	CreatedAt time.Time       `db:"created_at" json:"created_at"`
}

type Transaction struct {
	ID            uuid.UUID       `db:"id"`
	FromAccountID *uuid.UUID      `db:"from_account_id"`
	ToAccountID   *uuid.UUID      `db:"to_account_id"`
	Amount        decimal.Decimal `db:"amount"`
	Status        string          `db:"status"`
	CreatedAt     time.Time       `db:"created_at"`
}
