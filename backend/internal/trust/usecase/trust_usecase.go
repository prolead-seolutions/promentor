package usecase

import (
	"context"
	"errors"

	"promentor/internal/trust/domain"
	"promentor/pkg/models"
)

type trustUsecase struct {
	repo domain.TrustRepository
}

func NewTrustUsecase(repo domain.TrustRepository) domain.TrustUsecase {
	return &trustUsecase{repo: repo}
}

func (u *trustUsecase) SubmitIDVerification(ctx context.Context, userID string, input domain.SubmitIDVerificationInput) (*models.IdentityVerification, error) {
	if input.DocumentURL == "" {
		return nil, errors.New("document_url is required")
	}
	if input.DocType == "" {
		input.DocType = "passport"
	}

	iv := &models.IdentityVerification{
		UserID:      userID,
		DocumentURL: input.DocumentURL,
		DocType:     input.DocType,
		Status:      "pending",
	}

	if err := u.repo.CreateOrUpdateIDVerification(ctx, iv); err != nil {
		return nil, err
	}
	return iv, nil
}

func (u *trustUsecase) GetIDVerificationStatus(ctx context.Context, userID string) (*models.IdentityVerification, error) {
	return u.repo.GetIDVerificationByUserID(ctx, userID)
}

func (u *trustUsecase) ListIDVerifications(ctx context.Context, status string) ([]models.IdentityVerification, error) {
	return u.repo.ListIDVerifications(ctx, status)
}

func (u *trustUsecase) ReviewIDVerification(ctx context.Context, adminID, ivID, status, note string) error {
	if status != "approved" && status != "rejected" {
		return errors.New("invalid status: must be approved or rejected")
	}
	return u.repo.UpdateIDVerificationStatus(ctx, ivID, status, note, adminID)
}

func (u *trustUsecase) OpenDispute(ctx context.Context, userID string, input domain.OpenDisputeInput) (*models.Dispute, error) {
	if input.SessionID == "" {
		return nil, errors.New("session_id is required")
	}
	if input.Reason == "" {
		return nil, errors.New("reason is required")
	}

	dispute := &models.Dispute{
		SessionID: input.SessionID,
		OpenedBy:  userID,
		Reason:    input.Reason,
		Evidence:  input.Evidence,
		Status:    "open",
	}

	if err := u.repo.CreateDispute(ctx, dispute); err != nil {
		return nil, err
	}
	return dispute, nil
}

func (u *trustUsecase) GetDispute(ctx context.Context, id string) (*models.Dispute, error) {
	return u.repo.GetDisputeByID(ctx, id)
}

func (u *trustUsecase) ListDisputes(ctx context.Context, status string) ([]models.Dispute, error) {
	return u.repo.ListDisputes(ctx, status)
}

func (u *trustUsecase) ListUserDisputes(ctx context.Context, userID string) ([]models.Dispute, error) {
	return u.repo.ListUserDisputes(ctx, userID)
}

func (u *trustUsecase) ResolveDispute(ctx context.Context, adminID, disputeID string, input domain.ResolveDisputeInput) error {
	if input.Status == "" {
		return errors.New("status is required")
	}
	return u.repo.ResolveDispute(ctx, disputeID, input.Status, input.AdminNote, adminID, input.RefundCents)
}

func (u *trustUsecase) SetRecordingConsent(ctx context.Context, sessionID, userID string, consented bool) error {
	if sessionID == "" || userID == "" {
		return errors.New("session_id and user_id are required")
	}
	return u.repo.SetRecordingConsent(ctx, sessionID, userID, consented)
}

func (u *trustUsecase) GetRecordingConsentStatus(ctx context.Context, sessionID string) (*domain.RecordingConsentStatus, error) {
	consents, err := u.repo.GetRecordingConsents(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	allConsented := len(consents) >= 2
	for _, c := range consents {
		if !c.Consented {
			allConsented = false
			break
		}
	}

	return &domain.RecordingConsentStatus{
		SessionID:    sessionID,
		AllConsented: allConsented,
		Consents:     consents,
	}, nil
}

func (u *trustUsecase) CreateReport(ctx context.Context, reporterID string, input domain.CreateReportInput) (*models.Report, error) {
	if input.EntityType == "" || input.EntityID == "" || input.Reason == "" {
		return nil, errors.New("entity_type, entity_id and reason are required")
	}

	report := &models.Report{
		ReporterID: reporterID,
		EntityType: input.EntityType,
		EntityID:   input.EntityID,
		Reason:     input.Reason,
		Details:    input.Details,
		Status:     "pending",
	}

	if err := u.repo.CreateReport(ctx, report); err != nil {
		return nil, err
	}
	return report, nil
}

func (u *trustUsecase) GetAdminReports(ctx context.Context, status string) ([]models.Report, error) {
	return u.repo.GetReports(ctx, status)
}

func (u *trustUsecase) ResolveReport(ctx context.Context, adminID, reportID, status string) error {
	if status == "" {
		status = "resolved"
	}
	return u.repo.ResolveReport(ctx, reportID, status, adminID)
}
