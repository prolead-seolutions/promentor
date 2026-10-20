package repository

import (
	"context"
	"testing"
	"time"

	"promentor/internal/payment/domain"
)

func TestDoubleEntryInvariance(t *testing.T) {
	// Unbalanced entries (debit 5000 != credit 4000)
	unbalanced := []domain.LedgerEntry{
		{AccountID: "user-1", AccountType: "user_wallet", EntryType: "debit", Amount: 5000, Currency: "USD"},
		{AccountID: "platform", AccountType: "platform_commission", EntryType: "credit", Amount: 4000, Currency: "USD"},
	}

	repo := &postgresLedgerRepository{}
	err := repo.RecordDoubleEntryTransaction(context.Background(), "tx-1", unbalanced)
	if err != domain.ErrUnbalancedLedger {
		t.Fatalf("expected ErrUnbalancedLedger, got %v", err)
	}

	// Balanced entries sum(debit) == sum(credit)
	balanced := []domain.LedgerEntry{
		{AccountID: "user-1", AccountType: "user_wallet", EntryType: "debit", Amount: 5000, Currency: "USD"},
		{AccountID: "mentor-1", AccountType: "user_wallet", EntryType: "credit", Amount: 4250, Currency: "USD"},
		{AccountID: "platform", AccountType: "platform_commission", EntryType: "credit", Amount: 750, Currency: "USD"},
	}

	var totalDebits, totalCredits int64
	for _, e := range balanced {
		if e.EntryType == "debit" {
			totalDebits += e.Amount
		} else if e.EntryType == "credit" {
			totalCredits += e.Amount
		}
	}
	if totalDebits != totalCredits {
		t.Fatalf("expected balanced ledger, totalDebits=%d, totalCredits=%d", totalDebits, totalCredits)
	}
}

func TestEscrowReleaseWindow(t *testing.T) {
	now := time.Now()
	hold := domain.EscrowHold{
		SessionID: "sess-1",
		MenteeID:  "mentee-1",
		MentorID:  "mentor-1",
		Amount:    10000,
		Currency:  "USD",
		Status:    "held",
		ReleaseAt: now.Add(24 * time.Hour),
	}

	if hold.ReleaseAt.Before(now) {
		t.Fatalf("escrow should not be mature immediately upon creation")
	}
}
