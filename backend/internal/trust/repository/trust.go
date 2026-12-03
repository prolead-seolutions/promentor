package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"promentor/internal/trust/domain"
	"promentor/pkg/models"
)

type postgresTrustRepo struct {
	db *gorm.DB
}

func NewPostgresTrustRepo(db *gorm.DB) domain.TrustRepository {
	return &postgresTrustRepo{db: db}
}

func (r *postgresTrustRepo) CreateOrUpdateIDVerification(ctx context.Context, iv *models.IdentityVerification) error {
	var existing models.IdentityVerification
	err := r.db.WithContext(ctx).Where("user_id = ?", iv.UserID).First(&existing).Error
	if err == nil {
		existing.DocumentURL = iv.DocumentURL
		existing.DocType = iv.DocType
		existing.Status = "pending"
		existing.ReviewNote = ""
		existing.ReviewedBy = ""
		existing.ReviewedAt = nil
		existing.UpdatedAt = time.Now()
		*iv = existing
		return r.db.WithContext(ctx).Save(&existing).Error
	}
	iv.Status = "pending"
	return r.db.WithContext(ctx).Create(iv).Error
}

func (r *postgresTrustRepo) GetIDVerificationByUserID(ctx context.Context, userID string) (*models.IdentityVerification, error) {
	var iv models.IdentityVerification
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&iv).Error
	if err != nil {
		return nil, err
	}
	return &iv, nil
}

func (r *postgresTrustRepo) ListIDVerifications(ctx context.Context, status string) ([]models.IdentityVerification, error) {
	var list []models.IdentityVerification
	q := r.db.WithContext(ctx)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *postgresTrustRepo) UpdateIDVerificationStatus(ctx context.Context, id, status, reviewNote, reviewedBy string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.IdentityVerification{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":      status,
			"review_note": reviewNote,
			"reviewed_by": reviewedBy,
			"reviewed_at": &now,
			"updated_at":  now,
		}).Error
}

func (r *postgresTrustRepo) CreateDispute(ctx context.Context, dispute *models.Dispute) error {
	return r.db.WithContext(ctx).Create(dispute).Error
}

func (r *postgresTrustRepo) GetDisputeByID(ctx context.Context, id string) (*models.Dispute, error) {
	var d models.Dispute
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&d).Error
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *postgresTrustRepo) ListDisputes(ctx context.Context, status string) ([]models.Dispute, error) {
	var list []models.Dispute
	q := r.db.WithContext(ctx)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *postgresTrustRepo) ListUserDisputes(ctx context.Context, userID string) ([]models.Dispute, error) {
	var list []models.Dispute
	err := r.db.WithContext(ctx).Where("opened_by = ?", userID).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *postgresTrustRepo) ResolveDispute(ctx context.Context, id, status, adminNote, resolvedBy string, refundCents int64) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.Dispute{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       status,
			"admin_note":   adminNote,
			"resolved_by":  resolvedBy,
			"resolved_at":  &now,
			"refund_cents": refundCents,
			"updated_at":   now,
		}).Error
}

func (r *postgresTrustRepo) SetRecordingConsent(ctx context.Context, sessionID, userID string, consented bool) error {
	rc := &models.RecordingConsent{
		SessionID: sessionID,
		UserID:    userID,
		Consented: consented,
	}
	return r.db.WithContext(ctx).Where("session_id = ? AND user_id = ?", sessionID, userID).
		Assign(models.RecordingConsent{Consented: consented, UpdatedAt: time.Now()}).
		FirstOrCreate(rc).Error
}

func (r *postgresTrustRepo) GetRecordingConsents(ctx context.Context, sessionID string) ([]models.RecordingConsent, error) {
	var list []models.RecordingConsent
	err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).Find(&list).Error
	return list, err
}

func (r *postgresTrustRepo) CreateReport(ctx context.Context, report *models.Report) error {
	return r.db.WithContext(ctx).Create(report).Error
}

func (r *postgresTrustRepo) GetReports(ctx context.Context, status string) ([]models.Report, error) {
	var list []models.Report
	q := r.db.WithContext(ctx)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *postgresTrustRepo) ResolveReport(ctx context.Context, reportID, status, resolvedBy string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.Report{}).
		Where("id = ?", reportID).
		Updates(map[string]interface{}{
			"status":      status,
			"resolved_by": resolvedBy,
			"resolved_at": &now,
		}).Error
}
