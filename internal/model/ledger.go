package model

import "time"

type AccountType string

const (
	AccountAsset     AccountType = "asset"
	AccountLiability AccountType = "liability"
)

type EntryType string

const (
	EntryDebit  EntryType = "debit"
	EntryCredit EntryType = "credit"
)

type Account struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Type      AccountType `json:"type"`
	Currency  string      `json:"currency"`
	CreatedAt time.Time   `json:"created_at"`
}

type CreateAccountRequest struct {
	Name     string      `json:"name"`
	Type     AccountType `json:"type"`
	Currency string      `json:"currency"`
}

type Transaction struct {
	ID             string    `json:"id"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
}

type Entry struct {
	ID            int64     `json:"id"`
	TransactionID string    `json:"transaction_id"`
	AccountID     string    `json:"account_id"`
	Type          EntryType `json:"type"`
	Amount        int64     `json:"amount"` // Минимальная единица (цент/копейка)
	CreatedAt     time.Time `json:"created_at"`
}

type CreateEntryRequest struct {
	AccountID string    `json:"account_id"`
	Type      EntryType `json:"type"`
	Amount    int64     `json:"amount"`
}

type CreateTransactionRequest struct {
	Description string               `json:"description"`
	Entries     []CreateEntryRequest `json:"entries"`
}

type BalanceResponse struct {
	AccountID string `json:"account_id"`
	Balance   int64  `json:"balance"` // debit - credit (for assets) or credit - debit (for liabilities)
	Currency  string `json:"currency"`
}

type StatementResponse struct {
	Account   Account `json:"account"`
	Statement []Entry `json:"statement"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
