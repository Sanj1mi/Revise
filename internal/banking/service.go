package banking

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Service interface {
	OpenAccount(ctx context.Context, userID uuid.UUID, req CreateAccountRequest) (*AccountResponse, error)
	IssueCard(ctx context.Context, userID uuid.UUID, req CreateCardRequest) (*CardResponse, error)
	MakeTransfer(ctx context.Context, userID uuid.UUID, req TransferRequest) error
	GetProfile(ctx context.Context, userID uuid.UUID) (*UserBankingProfile, error)
}

type bankingService struct {
	repo BankingRepository
}

func NewService(repo BankingRepository) Service {
	return &bankingService{repo: repo}
}

func (s *bankingService) OpenAccount(ctx context.Context, userID uuid.UUID, req CreateAccountRequest) (*AccountResponse, error) {
	newIBAN := NewGeneratedIBAN(req.Currency)

	ibanStr := newIBAN.String()

	acc, err := s.repo.CreateAccount(ctx, userID, ibanStr, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("service create account (_-_): %w", err)
	}

	return &AccountResponse{
		ID:        acc.ID,
		IBAN:      acc.IBAN,
		Balance:   acc.Balance,
		Currency:  acc.Currency,
		CreatedAt: acc.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *bankingService) IssueCard(ctx context.Context, userID uuid.UUID, req CreateCardRequest) (*CardResponse, error) {
	cardNumber := fmt.Sprintf("4422%012d", rand.Int63n(1e12))
	cvv := fmt.Sprintf("%03d", rand.Intn(1000))
	expDate := time.Now().AddDate(5, 0, 0)

	card, err := s.repo.CreateCard(ctx, userID, req.AccountID, cardNumber, cvv, expDate)
	if err != nil {
		return nil, err
	}

	return &CardResponse{
		ID:       card.ID,
		Number:   maskCardNumber(cardNumber),
		ExpDate:  card.ExpDate.Format("01/06"),
		IsActive: card.IsActive,
	}, nil
}

func (s *bankingService) MakeTransfer(ctx context.Context, userID uuid.UUID, req TransferRequest) error {
	if req.FromAccountID == req.ToAccountID {
		return fmt.Errorf("cannot transfer to same account (_-_)")
	}

	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("cannot transfer value less than 0 (_-_)")
	}

	err := s.repo.Transfer(ctx, userID, req.FromAccountID, req.ToAccountID, req.Amount)
	if err != nil {
		return fmt.Errorf("transfer failed: %w", err)
	}
	return nil
}

func (s *bankingService) GetProfile(ctx context.Context, userID uuid.UUID) (*UserBankingProfile, error) {
	acc, err := s.repo.GetAccountByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account (x-x): %w", err)
	}

	cards, err := s.repo.GetCardsByAccountID(ctx, acc.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cards (x-x): %w", err)
	}

	var CardResponses []CardResponse
	for _, c := range cards {
		CardResponses = append(CardResponses, CardResponse{
			ID:       c.ID,
			Number:   maskCardNumber(c.Number),
			ExpDate:  c.ExpDate.Format("01/06"),
			IsActive: c.IsActive,
		})
	}

	return &UserBankingProfile{
		Account: AccountResponse{
			ID:        acc.ID,
			IBAN:      acc.IBAN,
			Balance:   acc.Balance,
			Currency:  acc.Currency,
			CreatedAt: acc.CreatedAt.Format(time.RFC3339),
		},
		Cards: CardResponses,
	}, nil
}

func maskCardNumber(n string) string {
	runes := []rune(n)
	lastPartition := len(runes) - 4

	var builder strings.Builder

	for i, r := range runes {
		if i < lastPartition {
			if unicode.IsDigit(r) {
				builder.WriteRune('*')
			} else {
				builder.WriteRune(r)
			}
		} else {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
