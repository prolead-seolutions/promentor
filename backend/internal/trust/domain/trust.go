package domain

import (
	"context"

	"promentor/pkg/models"
)

type SubmitIDVerificationInput struct {
	DocumentURL string `json:"document_url"`
	DocType     string `json:"doc_type"`
}

type OpenDisputeInput struct {
	SessionID string `json:"session_id"`
	Reason    string `json:"reason"`
	Evidence  string `json:"evidence"`
}

type ResolveDisputeInput struct {
	Status      string `json:"status"` // 'resolved_mentor', 'resolved_mentee', 'dismissed'
	AdminNote   string `json:"admin_note"`
	RefundCents int64  `json:"refund_cents"`
}

type CreateReportInput struct {
	EntityType string `json:"entity_type"` // 'user', 'message', 'review', 'content'
	EntityID   string `json:"entity_id"`
	Reason     string `json:"reason"`
	Details    string `json:"details"`
}

type RecordingConsentStatus struct {
	SessionID    string `json:"session_id"`
	AllConsented bool   `json:"all_consented"`
	Consents     []models.RecordingConsent `json:"consents"`
}

type TrustRepository interface {
	CreateOrUpdateIDVerification(ctx context.Context, iv *models.IdentityVerification) error
	GetIDVerificationByUserID(ctx context.Context, userID string) (*models.IdentityVerification, error)
	ListIDVerifications(ctx context.Context, status string) ([]models.IdentityVerification, error)
	UpdateIDVerificationStatus(ctx context.Context, id, status, reviewNote, reviewedBy string) error

	CreateDispute(ctx context.Context, dispute *models.Dispute) error
	GetDisputeByID(ctx context.Context, id string) (*models.Dispute, error)
	ListDisputes(ctx context.Context, status string) ([]models.Dispute, error)
	ListUserDisputes(ctx context.Context, userID string) ([]models.Dispute, error)
	ResolveDispute(ctx context.Context, id, status, adminNote, resolvedBy string, refundCents int64) error

	SetRecordingConsent(ctx context.Context, sessionID, userID string, consented bool) error
	GetRecordingConsents(ctx context.Context, sessionID string) ([]models.RecordingConsent, error)

	CreateReport(ctx context.Context, report *models.Report) error
	GetReports(ctx context.Context, status string) ([]models.Report, error)
	ResolveReport(ctx context.Context, reportID, status, resolvedBy string) error
}

type TrustUsecase interface {
	SubmitIDVerification(ctx context.Context, userID string, input SubmitIDVerificationInput) (*models.IdentityVerification, error)
	GetIDVerificationStatus(ctx context.Context, userID string) (*models.IdentityVerification, error)
	ListIDVerifications(ctx context.Context, status string) ([]models.IdentityVerification, error)
	ReviewIDVerification(ctx context.Context, adminID, ivID, status, note string) error

	OpenDispute(ctx context.Context, userID string, input OpenDisputeInput) (*models.Dispute, error)
	GetDispute(ctx context.Context, id string) (*models.Dispute, error)
	ListDisputes(ctx context.Context, status string) ([]models.Dispute, error)
	ListUserDisputes(ctx context.Context, userID string) ([]models.Dispute, error)
	ResolveDispute(ctx context.Context, adminID, disputeID string, input ResolveDisputeInput) error

	SetRecordingConsent(ctx context.Context, sessionID, userID string, consented bool) error
	GetRecordingConsentStatus(ctx context.Context, sessionID string) (*RecordingConsentStatus, error)

	CreateReport(ctx context.Context, reporterID string, input CreateReportInput) (*models.Report, error)
	GetAdminReports(ctx context.Context, status string) ([]models.Report, error)
	ResolveReport(ctx context.Context, adminID, reportID, status string) error
}
