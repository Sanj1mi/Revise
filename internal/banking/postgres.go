package banking

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

type postgresRepo struct {
	db *sqlx.DB
}

func NewBankingRepository(db *sqlx.DB) BankingRepository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) CreateAccount(ctx context.Context, userID uuid.UUID, iban, currency string) (*Account, error) {
	var acc Account
	query := `
		INSERT INTO accounts (user_id, iban, currency)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, iban, balance, currency, created_at
	`

	err := r.db.GetContext(ctx, &acc, query, userID, iban, currency)
	if err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *postgresRepo) CreateCard(ctx context.Context, userID, accountID uuid.UUID, number, cvv string, expDate time.Time) (*Card, error) {
	var card Card
	query := `
		INSERT INTO cards (account_id, number, cvv, exp_date)
		SELECT $1, $2, $3, $4
		FROM accounts
		WHERE id = $1 AND user_id = $5
		RETURNING id, account_id, number, cvv, exp_date, is_active
	`

	err := r.db.GetContext(ctx, &card, query, accountID, number, cvv, expDate, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("failed to create card: %w", ErrAccessDenied)
		}
		return nil, err
	}
	return &card, nil
}

func (r *postgresRepo) GetAccountByUserID(ctx context.Context, userID uuid.UUID) (*Account, error) {
	var acc Account
	query := `SELECT * FROM accounts WHERE user_id = $1`
	if err := r.db.GetContext(ctx, &acc, query, userID); err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *postgresRepo) GetCardsByAccountID(ctx context.Context, accountID uuid.UUID) ([]Card, error) {
	var cards []Card
	query := `SELECT * FROM cards WHERE account_id = $1`
	if err := r.db.SelectContext(ctx, &cards, query, accountID); err != nil {
		return nil, err
	}
	return cards, nil
}

func (r *postgresRepo) GetTransactionHistory(ctx context.Context, accountID uuid.UUID) ([]Transaction, error) {
	var tLogs []Transaction
	query := `
		SELECT id, from_account_id, to_account_id, amount, status, created_at
		FROM transactions 
		WHERE from_account_id = $1 or to_account_id = $2
		ORDER BY created_at DESC
	`

	if err := r.db.SelectContext(ctx, &tLogs, query, accountID, accountID); err != nil {
		return nil, err
	}
	return tLogs, nil
}

func (r *postgresRepo) ToggleCardStatus(ctx context.Context, cardID uuid.UUID, isActive bool) error {
	query := `UPDATE cards SET is_active = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, isActive, cardID)
	return err
}

func (r *postgresRepo) Transfer(ctx context.Context, userID, fromID, toID uuid.UUID, amount decimal.Decimal) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queryDebit := `
		UPDATE accounts 
		SET balance = balance - $1
		WHERE id = $2 AND user_id = $3 AND balance >= $1`
	res, err := tx.ExecContext(ctx, queryDebit, amount, fromID, userID)
	if err != nil {
		return err
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("something went wrong... or LOW_BALANCE")
	}

	queryCredit := `UPDATE accounts SET balance = balance + $1 WHERE id = $2`
	if _, err := tx.ExecContext(ctx, queryCredit, amount, toID); err != nil {
		return err
	}

	queryLog := `
		INSERT INTO transactions (from_account_id, to_account_id, amount) 
		VALUES ($1, $2, $3)
	`
	if _, err := tx.ExecContext(ctx, queryLog, fromID, toID, amount); err != nil {
		return err
	}
	return tx.Commit()
}
