package repository

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PayoutRecord maps the DB row to what the Solana client needs
type PayoutRecord struct {
	DisbursementID string
	EmployeeWallet string
	AmountLamports uint64
}

type DB struct {
	Pool *pgxpool.Pool
}

// NewDB initializes the pgx connection pool
func NewDB(connString string) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %v", err)
	}
	return &DB{Pool: pool}, nil
}

// GetPendingPayouts finds all unpaid wages and the corresponding employee wallets
func (db *DB) GetPendingPayouts(ctx context.Context) ([]PayoutRecord, error) {
	query := `
		SELECT d.id, e.solana_wallet_address, d.amount_usdc 
		FROM disbursements d
		JOIN employees e ON d.employee_id = e.id
		WHERE d.status = 'pending'
	`

	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payouts []PayoutRecord
	for rows.Next() {
		var p PayoutRecord
		var amountUSDC float64

		if err := rows.Scan(&p.DisbursementID, &p.EmployeeWallet, &amountUSDC); err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}
		p.AmountLamports = uint64(amountUSDC * 10000000)
		payouts = append(payouts, p)
	}

	return payouts, nil
}

// MarkPayoutCompleted updates the records with the Solana transaction signature
func (db *DB) MarkPayoutsCompleted(ctx context.Context, ids []string, signature string) error {
	query := `
		UPDATE disbursements 
		SET status = 'completed', tx_signature = $1 
		WHERE id = ANY($2)
	`
	_, err := db.Pool.Exec(ctx, query, signature, ids)
	return err
}
