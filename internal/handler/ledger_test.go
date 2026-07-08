package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/user/wallet-ledger/internal/model"
)

func withChiURLParam(r *http.Request, key, value string) *http.Request {
	chiCtx := chi.NewRouteContext()
	chiCtx.URLParams.Add(key, value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, chiCtx))
}

type mockLedgerService struct {
	createAccountFn      func(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error)
	processTransactionFn func(ctx context.Context, idempotencyKey string, req *model.CreateTransactionRequest) (*model.Transaction, error)
	getBalanceFn         func(ctx context.Context, accountID string) (*model.BalanceResponse, error)
	getStatementFn       func(ctx context.Context, accountID string) (*model.StatementResponse, error)
}

func (m *mockLedgerService) CreateAccount(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error) {
	return m.createAccountFn(ctx, req)
}
func (m *mockLedgerService) ProcessTransaction(ctx context.Context, idempotencyKey string, req *model.CreateTransactionRequest) (*model.Transaction, error) {
	return m.processTransactionFn(ctx, idempotencyKey, req)
}
func (m *mockLedgerService) GetBalance(ctx context.Context, accountID string) (*model.BalanceResponse, error) {
	return m.getBalanceFn(ctx, accountID)
}
func (m *mockLedgerService) GetStatement(ctx context.Context, accountID string) (*model.StatementResponse, error) {
	return m.getStatementFn(ctx, accountID)
}

func TestCreateAccountHandler_Success(t *testing.T) {
	mock := &mockLedgerService{
		createAccountFn: func(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error) {
			return &model.Account{ID: "acc-1", Name: "Test Wallet", Type: model.AccountLiability}, nil
		},
	}
	h := NewLedgerHandler(mock)

	body := `{"name":"Test Wallet","type":"liability","currency":"USD"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateAccount(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestCreateAccountHandler_InvalidJSON(t *testing.T) {
	h := NewLedgerHandler(&mockLedgerService{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/accounts", strings.NewReader(`invalid`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateAccount(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreateTransactionHandler_Success(t *testing.T) {
	mock := &mockLedgerService{
		processTransactionFn: func(ctx context.Context, key string, req *model.CreateTransactionRequest) (*model.Transaction, error) {
			return &model.Transaction{ID: "tx-1", Description: "transfer"}, nil
		},
	}
	h := NewLedgerHandler(mock)

	body := `{"description":"transfer","entries":[{"account_id":"acc-1","type":"debit","amount":100},{"account_id":"acc-2","type":"credit","amount":100}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/transactions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateTransaction(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestCreateTransactionHandler_Error(t *testing.T) {
	mock := &mockLedgerService{
		processTransactionFn: func(ctx context.Context, key string, req *model.CreateTransactionRequest) (*model.Transaction, error) {
			return nil, context.DeadlineExceeded
		},
	}
	h := NewLedgerHandler(mock)

	body := `{"description":"test","entries":[]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/transactions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateTransaction(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected %d, got %d", http.StatusUnprocessableEntity, w.Code)
	}
}

func TestGetBalanceHandler_Success(t *testing.T) {
	mock := &mockLedgerService{
		getBalanceFn: func(ctx context.Context, accountID string) (*model.BalanceResponse, error) {
			return &model.BalanceResponse{AccountID: accountID, Balance: 1000, Currency: "USD"}, nil
		},
	}
	h := NewLedgerHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/accounts/acc-1/balance", nil)
	req = withChiURLParam(req, "id", "acc-1")
	w := httptest.NewRecorder()

	h.GetBalance(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetBalanceHandler_NotFound(t *testing.T) {
	mock := &mockLedgerService{
		getBalanceFn: func(ctx context.Context, accountID string) (*model.BalanceResponse, error) {
			return nil, context.Canceled
		},
	}
	h := NewLedgerHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/accounts/nonexistent/balance", nil)
	req = withChiURLParam(req, "id", "nonexistent")
	w := httptest.NewRecorder()

	h.GetBalance(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected %d, got %d", http.StatusNotFound, w.Code)
	}
}
