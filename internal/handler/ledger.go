package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/user/wallet-ledger/internal/middleware"
	"github.com/user/wallet-ledger/internal/model"
)

type LedgerService interface {
	CreateAccount(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error)
	ProcessTransaction(ctx context.Context, idempotencyKey string, req *model.CreateTransactionRequest) (*model.Transaction, error)
	GetBalance(ctx context.Context, accountID string) (*model.BalanceResponse, error)
	GetStatement(ctx context.Context, accountID string) (*model.StatementResponse, error)
}

type LedgerHandler struct {
	svc LedgerService
}

func NewLedgerHandler(svc LedgerService) *LedgerHandler {
	return &LedgerHandler{svc: svc}
}

func (h *LedgerHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req model.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON"})
		return
	}

	account, err := h.svc.CreateAccount(r.Context(), &req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, account)
}

func (h *LedgerHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON"})
		return
	}

	idempotencyKey := middleware.GetIdempotencyKey(r.Context())

	tx, err := h.svc.ProcessTransaction(r.Context(), idempotencyKey, &req)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, model.ErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, tx)
}

func (h *LedgerHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")
	if accountID == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "account id is required"})
		return
	}

	balance, err := h.svc.GetBalance(r.Context(), accountID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, balance)
}

func (h *LedgerHandler) GetStatement(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "id")
	if accountID == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "account id is required"})
		return
	}

	statement, err := h.svc.GetStatement(r.Context(), accountID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, statement)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
