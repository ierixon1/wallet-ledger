package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/user/wallet-ledger/internal/model"
)

const maxRetries = 10

type LedgerRepository interface {
	CreateAccount(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error)
	GetAccount(ctx context.Context, id string) (*model.Account, error)
	CreateTransaction(ctx context.Context, tx *model.Transaction, entries []model.Entry) error
	GetBalance(ctx context.Context, accountID string) (int64, error)
	GetStatement(ctx context.Context, accountID string) ([]model.Entry, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func NewPGPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 10
	cfg.MinConns = 2
	cfg.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func isSerializationFailure(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40001"
}

func (r *PostgresRepository) withSerializableTx(ctx context.Context, fn func(pgx.Tx) error) error {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
		if err != nil {
			return err
		}

		err = fn(tx)
		if err != nil {
			tx.Rollback(ctx)
			if isSerializationFailure(err) {
				lastErr = err
				time.Sleep(time.Duration(10*(i+1)) * time.Millisecond)
				continue
			}
			return err
		}

		if err := tx.Commit(ctx); err != nil {
			if isSerializationFailure(err) {
				lastErr = err
				time.Sleep(time.Duration(10*(i+1)) * time.Millisecond)
				continue
			}
			return err
		}
		return nil
	}
	return lastErr
}

func (r *PostgresRepository) CreateAccount(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error) {
	account := &model.Account{}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO accounts (name, type, currency) VALUES ($1, $2, $3)
		 RETURNING id, name, type, currency, created_at`,
		req.Name, req.Type, req.Currency,
	).Scan(&account.ID, &account.Name, &account.Type, &account.Currency, &account.CreatedAt)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *PostgresRepository) GetAccount(ctx context.Context, id string) (*model.Account, error) {
	account := &model.Account{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, type, currency, created_at FROM accounts WHERE id = $1`, id,
	).Scan(&account.ID, &account.Name, &account.Type, &account.Currency, &account.CreatedAt)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *PostgresRepository) CreateTransaction(ctx context.Context, tx *model.Transaction, entries []model.Entry) error {
	return r.withSerializableTx(ctx, func(pgxTx pgx.Tx) error {
		var txID string
		err := pgxTx.QueryRow(ctx,
			`INSERT INTO transactions (idempotency_key, description) VALUES ($1, $2) RETURNING id`,
			tx.IdempotencyKey, tx.Description,
		).Scan(&txID)
		if err != nil {
			return err
		}
		tx.ID = txID

		for _, entry := range entries {
			_, err := pgxTx.Exec(ctx,
				`INSERT INTO entries (transaction_id, account_id, type, amount) VALUES ($1, $2, $3, $4)`,
				txID, entry.AccountID, entry.Type, entry.Amount,
			)
			if err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *PostgresRepository) GetBalance(ctx context.Context, accountID string) (int64, error) {
	var debitSum, creditSum int64

	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM entries WHERE account_id = $1 AND type = 'debit'`, accountID,
	).Scan(&debitSum)
	if err != nil {
		return 0, err
	}

	err = r.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM entries WHERE account_id = $1 AND type = 'credit'`, accountID,
	).Scan(&creditSum)
	if err != nil {
		return 0, err
	}

	return debitSum - creditSum, nil
}

func (r *PostgresRepository) GetStatement(ctx context.Context, accountID string) ([]model.Entry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, transaction_id, account_id, type, amount, created_at
		 FROM entries WHERE account_id = $1 ORDER BY created_at DESC`, accountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []model.Entry
	for rows.Next() {
		var e model.Entry
		if err := rows.Scan(&e.ID, &e.TransactionID, &e.AccountID, &e.Type, &e.Amount, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}
