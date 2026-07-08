package handler

import (
	"github.com/go-chi/chi/v5"
	"github.com/user/wallet-ledger/internal/config"
	"github.com/user/wallet-ledger/internal/middleware"
	"github.com/user/wallet-ledger/internal/repository"
	"github.com/user/wallet-ledger/internal/service"
)

func NewRouter(cfg *config.Config, ledgerRepo repository.LedgerRepository, idempRepo repository.IdempotencyRepository) *chi.Mux {
	r := chi.NewRouter()

	svc := service.NewLedgerService(ledgerRepo, idempRepo, cfg)

	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(middleware.Idempotency)

	h := NewLedgerHandler(svc)

	r.Post("/api/v1/accounts", h.CreateAccount)
	r.Post("/api/v1/transactions", h.CreateTransaction)
	r.Get("/api/v1/accounts/{id}/balance", h.GetBalance)
	r.Get("/api/v1/accounts/{id}/statement", h.GetStatement)

	return r
}
