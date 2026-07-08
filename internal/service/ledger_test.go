package service

import (
	"context"
	"testing"

	"github.com/user/wallet-ledger/internal/model"
)

type mockLedgerRepo struct {
	createAccountFn     func(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error)
	getAccountFn        func(ctx context.Context, id string) (*model.Account, error)
	createTransactionFn func(ctx context.Context, tx *model.Transaction, entries []model.Entry) error
	getBalanceFn        func(ctx context.Context, accountID string) (int64, error)
	getStatementFn      func(ctx context.Context, accountID string) ([]model.Entry, error)
}

func (m *mockLedgerRepo) CreateAccount(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error) {
	return m.createAccountFn(ctx, req)
}
func (m *mockLedgerRepo) GetAccount(ctx context.Context, id string) (*model.Account, error) {
	return m.getAccountFn(ctx, id)
}
func (m *mockLedgerRepo) CreateTransaction(ctx context.Context, tx *model.Transaction, entries []model.Entry) error {
	return m.createTransactionFn(ctx, tx, entries)
}
func (m *mockLedgerRepo) GetBalance(ctx context.Context, accountID string) (int64, error) {
	return m.getBalanceFn(ctx, accountID)
}
func (m *mockLedgerRepo) GetStatement(ctx context.Context, accountID string) ([]model.Entry, error) {
	return m.getStatementFn(ctx, accountID)
}

type mockIdempRepo struct {
	getFn func(ctx context.Context, key string) (interface{}, bool, error)
	setFn func(ctx context.Context, key string, value interface{}) error
}

func (m *mockIdempRepo) Get(ctx context.Context, key string) (interface{}, bool, error) {
	return m.getFn(ctx, key)
}
func (m *mockIdempRepo) Set(ctx context.Context, key string, value interface{}) error {
	return m.setFn(ctx, key, value)
}

func TestLedgerService_CreateAccount_Success(t *testing.T) {
	mock := &mockLedgerRepo{
		createAccountFn: func(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error) {
			return &model.Account{
				ID:   "acc-1",
				Name: req.Name,
				Type: req.Type,
			}, nil
		},
	}
	svc := NewLedgerService(mock, &mockIdempRepo{}, nil)
	acc, err := svc.CreateAccount(context.Background(), &model.CreateAccountRequest{
		Name: "Main Wallet", Type: model.AccountLiability,
	})
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
	if acc.Name != "Main Wallet" {
		t.Errorf("expected Main Wallet, got %s", acc.Name)
	}
}

func TestLedgerService_ProcessTransaction_InvalidCount(t *testing.T) {
	mock := &mockLedgerRepo{}
	svc := NewLedgerService(mock, &mockIdempRepo{}, nil)
	_, err := svc.ProcessTransaction(context.Background(), "", &model.CreateTransactionRequest{
		Description: "test",
		Entries: []model.CreateEntryRequest{
			{AccountID: "acc-1", Type: model.EntryDebit, Amount: 100},
		},
	})
	if err != ErrInvalidEntryCount {
		t.Errorf("expected ErrInvalidEntryCount, got %v", err)
	}
}

func TestLedgerService_ProcessTransaction_Imbalanced(t *testing.T) {
	mock := &mockLedgerRepo{
		getAccountFn: func(ctx context.Context, id string) (*model.Account, error) {
			return &model.Account{ID: id, Type: model.AccountAsset}, nil
		},
	}
	svc := NewLedgerService(mock, &mockIdempRepo{}, nil)
	_, err := svc.ProcessTransaction(context.Background(), "", &model.CreateTransactionRequest{
		Description: "test",
		Entries: []model.CreateEntryRequest{
			{AccountID: "acc-1", Type: model.EntryDebit, Amount: 100},
			{AccountID: "acc-2", Type: model.EntryCredit, Amount: 50},
		},
	})
	if err != ErrImbalancedEntries {
		t.Errorf("expected ErrImbalancedEntries, got %v", err)
	}
}

func TestLedgerService_ProcessTransaction_Success(t *testing.T) {
	mock := &mockLedgerRepo{
		getAccountFn: func(ctx context.Context, id string) (*model.Account, error) {
			return &model.Account{ID: id, Type: model.AccountAsset}, nil
		},
		createTransactionFn: func(ctx context.Context, tx *model.Transaction, entries []model.Entry) error {
			tx.ID = "tx-1"
			return nil
		},
	}
	svc := NewLedgerService(mock, &mockIdempRepo{}, nil)
	tx, err := svc.ProcessTransaction(context.Background(), "", &model.CreateTransactionRequest{
		Description: "test",
		Entries: []model.CreateEntryRequest{
			{AccountID: "acc-1", Type: model.EntryDebit, Amount: 100},
			{AccountID: "acc-2", Type: model.EntryCredit, Amount: 100},
		},
	})
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
	if tx.ID != "tx-1" {
		t.Errorf("expected tx-1, got %s", tx.ID)
	}
}
