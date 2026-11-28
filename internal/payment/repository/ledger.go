package repository

import (
	"context"
	"time"

	"promentor/internal/payment/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type ledgerRepository struct {
	db *gorm.DB
}

// postgresLedgerRepository is kept as an alias for backwards-compatibility.
type postgresLedgerRepository = ledgerRepository

func NewLedgerRepository(db *gorm.DB) domain.LedgerRepository {
	return &ledgerRepository{db: db}
}

func NewPostgresLedgerRepository(db *gorm.DB) domain.LedgerRepository {
	return NewLedgerRepository(db)
}

func (r *ledgerRepository) RecordDoubleEntryTransaction(ctx context.Context, txID string, entries []domain.LedgerEntry) error {
	// Invariance check: sum(debits) must equal sum(credits)
	var totalDebits, totalCredits int64
	for _, e := range entries {
		switch e.EntryType {
		case "debit":
			totalDebits += e.Amount
		case "credit":
			totalCredits += e.Amount
		}
	}

	if totalDebits != totalCredits || len(entries) == 0 {
		return domain.ErrUnbalancedLedger
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, e := range entries {
			model := models.LedgerEntry{
				TransactionID: txID,
				AccountID:     e.AccountID,
				AccountType:   e.AccountType,
				EntryType:     e.EntryType,
				Amount:        e.Amount,
				Currency:      e.Currency,
				Description:   e.Description,
				CreatedAt:     time.Now().UTC(),
			}
			if err := tx.Create(&model).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ledgerRepository) GetAccountBalance(ctx context.Context, accountID string) (int64, error) {
	var credits, debits int64

	err := r.db.WithContext(ctx).Model(&models.LedgerEntry{}).
		Where("account_id = ? AND entry_type = 'credit'", accountID).
		Select("COALESCE(SUM(amount), 0)").Scan(&credits).Error
	if err != nil {
		return 0, err
	}

	err = r.db.WithContext(ctx).Model(&models.LedgerEntry{}).
		Where("account_id = ? AND entry_type = 'debit'", accountID).
		Select("COALESCE(SUM(amount), 0)").Scan(&debits).Error
	if err != nil {
		return 0, err
	}

	return credits - debits, nil
}

func (r *ledgerRepository) CreateEscrowHold(ctx context.Context, hold *domain.EscrowHold) error {
	model := models.EscrowHold{
		SessionID: hold.SessionID,
		MenteeID:  hold.MenteeID,
		MentorID:  hold.MentorID,
		Amount:    hold.Amount,
		Currency:  hold.Currency,
		Status:    "held",
		ReleaseAt: hold.ReleaseAt,
		CreatedAt: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Create(&model).Error
}

func (r *ledgerRepository) GetEscrowHoldBySession(ctx context.Context, sessionID string) (*domain.EscrowHold, error) {
	var model models.EscrowHold
	err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).First(&model).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrEscrowNotFound
		}
		return nil, err
	}

	return &domain.EscrowHold{
		ID:         model.ID,
		SessionID:  model.SessionID,
		MenteeID:   model.MenteeID,
		MentorID:   model.MentorID,
		Amount:     model.Amount,
		Currency:   model.Currency,
		Status:     model.Status,
		ReleaseAt:  model.ReleaseAt,
		ReleasedAt: model.ReleasedAt,
		CreatedAt:  model.CreatedAt,
	}, nil
}

func (r *ledgerRepository) UpdateEscrowHoldStatus(ctx context.Context, sessionID, status string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if status == "released" {
		now := time.Now().UTC()
		updates["released_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&models.EscrowHold{}).
		Where("session_id = ?", sessionID).
		Updates(updates).Error
}

func (r *ledgerRepository) GetMaturedEscrowHolds(ctx context.Context, now time.Time) ([]domain.EscrowHold, error) {
	var rows []models.EscrowHold
	err := r.db.WithContext(ctx).
		Where("status = 'held' AND release_at <= ?", now).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	res := make([]domain.EscrowHold, len(rows))
	for i, m := range rows {
		res[i] = domain.EscrowHold{
			ID:         m.ID,
			SessionID:  m.SessionID,
			MenteeID:   m.MenteeID,
			MentorID:   m.MentorID,
			Amount:     m.Amount,
			Currency:   m.Currency,
			Status:     m.Status,
			ReleaseAt:  m.ReleaseAt,
			ReleasedAt: m.ReleasedAt,
			CreatedAt:  m.CreatedAt,
		}
	}
	return res, nil
}
