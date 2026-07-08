package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/user/wallet-ledger/internal/config"
	"github.com/user/wallet-ledger/internal/model"
	"github.com/user/wallet-ledger/internal/repository"
)

var (
	ErrInvalidEntryCount    = errors.New("transaction must have at least 2 entries")
	ErrImbalancedEntries    = errors.New("total debits must equal total credits")
	ErrAccountNotFound      = errors.New("account not found")
	ErrNegativeBalance      = errors.New("insufficient funds")
	ErrInvalidAmount        = errors.New("amount must be positive")
	ErrUnknownAccountType   = errors.New("unknown account type")
	ErrIdempotencyConflict  = errors.New("idempotency key already exists with different request")
)

type LedgerService struct {
	repo      repository.LedgerRepository
	idempRepo repository.IdempotencyRepository
	cfg       *config.Config
}

func NewLedgerService(repo repository.LedgerRepository, idempRepo repository.IdempotencyRepository, cfg *config.Config) *LedgerService {
	return &LedgerService{repo: repo, idempRepo: idempRepo, cfg: cfg}
}

func (s *LedgerService) CreateAccount(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error) {
	if req.Type != model.AccountAsset && req.Type != model.AccountLiability {
		return nil, ErrUnknownAccountType
	}
	if req.Currency == "" {
		req.Currency = "USD"
	}
	return s.repo.CreateAccount(ctx, req)
}

func (s *LedgerService) ProcessTransaction(ctx context.Context, idempotencyKey string, req *model.CreateTransactionRequest) (*model.Transaction, error) {
	if idempotencyKey != "" {
		if existing, found, err := s.idempRepo.Get(ctx, idempotencyKey); err == nil && found {
			if tx, ok := existing.(*model.Transaction); ok {
				return tx, nil
			}
			return nil, ErrIdempotencyConflict
		}
	}

	if err := s.validateEntries(ctx, req); err != nil {
		return nil, err
	}

	tx := &model.Transaction{
		IdempotencyKey: idempotencyKey,
		Description:    req.Description,
	}

	entries := make([]model.Entry, len(req.Entries))
	for i, e := range req.Entries {
		entries[i] = model.Entry{
			AccountID: e.AccountID,
			Type:      e.Type,
			Amount:    e.Amount,
		}
	}

	if err := s.repo.CreateTransaction(ctx, tx, entries); err != nil {
		return nil, err
	}

	if idempotencyKey != "" {
		s.idempRepo.Set(ctx, idempotencyKey, tx)
	}

	return tx, nil
}

func (s *LedgerService) validateEntries(ctx context.Context, req *model.CreateTransactionRequest) error {
	if len(req.Entries) < 2 {
		return ErrInvalidEntryCount
	}

	var debitTotal, creditTotal int64
	for _, e := range req.Entries {
		if e.Amount <= 0 {
			return ErrInvalidAmount
		}

		_, err := s.repo.GetAccount(ctx, e.AccountID)
		if err != nil {
			return ErrAccountNotFound
		}

		if e.Type == model.EntryDebit {
			debitTotal += e.Amount
		} else if e.Type == model.EntryCredit {
			creditTotal += e.Amount
		} else {
			return fmt.Errorf("invalid entry type: %s", e.Type)
		}
	}

	if debitTotal != creditTotal {
		return ErrImbalancedEntries
	}

	return nil
}

func (s *LedgerService) GetBalance(ctx context.Context, accountID string) (*model.BalanceResponse, error) {
	account, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return nil, ErrAccountNotFound
	}

	balance, err := s.repo.GetBalance(ctx, accountID)
	if err != nil {
		return nil, err
	}

	return &model.BalanceResponse{
		AccountID: accountID,
		Balance:   balance,
		Currency:  account.Currency,
	}, nil
}

func (s *LedgerService) GetStatement(ctx context.Context, accountID string) (*model.StatementResponse, error) {
	account, err := s.repo.GetAccount(ctx, accountID)
	if err != nil {
		return nil, ErrAccountNotFound
	}

	entries, err := s.repo.GetStatement(ctx, accountID)
	if err != nil {
		return nil, err
	}

	return &model.StatementResponse{
		Account:   *account,
		Statement: entries,
	}, nil
}

func NewID() string {
	return uuid.New().String()
}
