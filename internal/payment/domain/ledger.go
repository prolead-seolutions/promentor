package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrUnbalancedLedger = errors.New("unbalanced double-entry transaction: total debits must equal total credits")
	ErrEscrowNotFound   = errors.New("escrow hold not found")
)

// LedgerEntry represents a debit or credit entry in the ledger.
type LedgerEntry struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transaction_id"`
	AccountID     string    `json:"account_id"`
	AccountType   string    `json:"account_type"` // "user_wallet", "platform_commission", "escrow_hold", "payout"
	EntryType     string    `json:"entry_type"`   // "debit" or "credit"
	Amount        int64     `json:"amount"`       // amount in smallest currency unit (cents)
	Currency      string    `json:"currency"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

// EscrowHold tracks funds locked until session completion.
type EscrowHold struct {
	ID         string     `json:"id"`
	SessionID  string     `json:"session_id"`
	MenteeID   string     `json:"mentee_id"`
	MentorID   string     `json:"mentor_id"`
	Amount     int64      `json:"amount"`
	Currency   string     `json:"currency"`
	Status     string     `json:"status"` // "held", "released", "refunded", "disputed"
	ReleaseAt  time.Time  `json:"release_at"`
	ReleasedAt *time.Time `json:"released_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// LedgerRepository defines operations for double-entry financial ledger and escrow records.
type LedgerRepository interface {
	RecordDoubleEntryTransaction(ctx context.Context, txID string, entries []LedgerEntry) error
	GetAccountBalance(ctx context.Context, accountID string) (int64, error)
	CreateEscrowHold(ctx context.Context, hold *EscrowHold) error
	GetEscrowHoldBySession(ctx context.Context, sessionID string) (*EscrowHold, error)
	UpdateEscrowHoldStatus(ctx context.Context, sessionID, status string) error
	GetMaturedEscrowHolds(ctx context.Context, now time.Time) ([]EscrowHold, error)
}
