package tests

import (
	"context"
	"testing"
	"time"

	"revise/internal/banking"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func cleanDB(t *testing.T, db *sqlx.DB) {
	_, err := db.Exec("TRUNCATE TABLE cards, accounts, users RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Не удалось очистить базу данных")
}

func setupTestDB(t *testing.T) *sqlx.DB {
	dsn := "host=localhost port=5432 user=kissune password=kissune dbname=fintech_db sslmode=disable"
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	cleanDB(t, db)
	return db
}

func TestPostgresRepo_CreateCard_Security(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	repo := banking.NewBankingRepository(db)
	ctx := context.Background()

	user1 := uuid.New()
	user2 := uuid.New()

	_, err := db.Exec("INSERT INTO users (id, login, password_hash) VALUES ($1, 'u1', 'p'), ($2, 'u2', 'p')", user1, user2)
	require.NoError(t, err)

	acc, err := repo.CreateAccount(ctx, user1, "BY881234", "BYN")
	require.NoError(t, err)
	require.NotNil(t, acc)

	t.Run("Успешное создание карты владельцем", func(t *testing.T) {
		card, err := repo.CreateCard(ctx, user1, acc.ID, "4422111122223333", "123", time.Now().AddDate(1, 0, 0))
		assert.NoError(t, err)
		assert.NotNil(t, card)
		if card != nil {
			assert.Equal(t, acc.ID, card.AccountID)
		}
	})

	t.Run("Отказ: Юзер 2 пытается выпустить карту на счет Юзера 1", func(t *testing.T) {
		card, err := repo.CreateCard(ctx, user2, acc.ID, "4422000000000000", "999", time.Now().AddDate(1, 0, 0))

		assert.Error(t, err)
		assert.Nil(t, card)
		assert.Contains(t, err.Error(), "access denied")
	})
}

func TestPostgresRepo_Transfer_Atomic(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	repo := banking.NewBankingRepository(db)
	ctx := context.Background()

	u1, u2 := uuid.New(), uuid.New()
	_, err := db.Exec("INSERT INTO users (id, login, password_hash) VALUES ($1, 't1', 'p'), ($2, 't2', 'p')", u1, u2)
	require.NoError(t, err)

	acc1, err := repo.CreateAccount(ctx, u1, "BY_SENDER", "BYN")
	require.NoError(t, err)
	acc2, err := repo.CreateAccount(ctx, u2, "BY_RECEIVER", "BYN")
	require.NoError(t, err)

	_, err = db.Exec("UPDATE accounts SET balance = 1000 WHERE id = $1", acc1.ID)
	require.NoError(t, err)

	t.Run("Перевод 400 BYN", func(t *testing.T) {
		amount := decimal.NewFromInt(400)
		err := repo.Transfer(ctx, u1, acc1.ID, acc2.ID, amount)
		assert.NoError(t, err)

		var b1, b2 float64
		err = db.Get(&b1, "SELECT balance FROM accounts WHERE id = $1", acc1.ID)
		assert.NoError(t, err)
		err = db.Get(&b2, "SELECT balance FROM accounts WHERE id = $1", acc2.ID)
		assert.NoError(t, err)

		assert.Equal(t, 600.0, b1)
		assert.Equal(t, 400.0, b2)
	})

	t.Run("Недостаточно средств", func(t *testing.T) {
		bigAmount := decimal.NewFromInt(10000)
		err := repo.Transfer(ctx, u1, acc1.ID, acc2.ID, bigAmount)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "LOW_BALANCE")
	})
}
