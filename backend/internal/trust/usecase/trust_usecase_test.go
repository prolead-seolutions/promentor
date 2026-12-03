package usecase_test

import (
	"context"
	"testing"

	"promentor/internal/trust/domain"
	"promentor/internal/trust/usecase"
	"promentor/pkg/models"
)

type mockTrustRepo struct {
	verifications map[string]*models.IdentityVerification
	disputes      map[string]*models.Dispute
	consents      map[string][]models.RecordingConsent
	reports       []models.Report
}

func newMockTrustRepo() *mockTrustRepo {
	return &mockTrustRepo{
		verifications: make(map[string]*models.IdentityVerification),
		disputes:      make(map[string]*models.Dispute),
		consents:      make(map[string][]models.RecordingConsent),
	}
}

func (m *mockTrustRepo) CreateOrUpdateIDVerification(ctx context.Context, iv *models.IdentityVerification) error {
	iv.ID = "iv-1"
	m.verifications[iv.UserID] = iv
	return nil
}

func (m *mockTrustRepo) GetIDVerificationByUserID(ctx context.Context, userID string) (*models.IdentityVerification, error) {
	if iv, ok := m.verifications[userID]; ok {
		return iv, nil
	}
	return nil, nil
}

func (m *mockTrustRepo) ListIDVerifications(ctx context.Context, status string) ([]models.IdentityVerification, error) {
	var list []models.IdentityVerification
	for _, iv := range m.verifications {
		if status == "" || iv.Status == status {
			list = append(list, *iv)
		}
	}
	return list, nil
}

func (m *mockTrustRepo) UpdateIDVerificationStatus(ctx context.Context, id, status, reviewNote, reviewedBy string) error {
	for _, iv := range m.verifications {
		if iv.ID == id {
			iv.Status = status
			iv.ReviewNote = reviewNote
			iv.ReviewedBy = reviewedBy
			return nil
		}
	}
	return nil
}

func (m *mockTrustRepo) CreateDispute(ctx context.Context, dispute *models.Dispute) error {
	dispute.ID = "disp-1"
	m.disputes[dispute.ID] = dispute
	return nil
}

func (m *mockTrustRepo) GetDisputeByID(ctx context.Context, id string) (*models.Dispute, error) {
	if d, ok := m.disputes[id]; ok {
		return d, nil
	}
	return nil, nil
}

func (m *mockTrustRepo) ListDisputes(ctx context.Context, status string) ([]models.Dispute, error) {
	var list []models.Dispute
	for _, d := range m.disputes {
		if status == "" || d.Status == status {
			list = append(list, *d)
		}
	}
	return list, nil
}

func (m *mockTrustRepo) ListUserDisputes(ctx context.Context, userID string) ([]models.Dispute, error) {
	var list []models.Dispute
	for _, d := range m.disputes {
		if d.OpenedBy == userID {
			list = append(list, *d)
		}
	}
	return list, nil
}

func (m *mockTrustRepo) ResolveDispute(ctx context.Context, id, status, adminNote, resolvedBy string, refundCents int64) error {
	if d, ok := m.disputes[id]; ok {
		d.Status = status
		d.AdminNote = adminNote
		d.ResolvedBy = resolvedBy
		d.RefundCents = refundCents
	}
	return nil
}

func (m *mockTrustRepo) SetRecordingConsent(ctx context.Context, sessionID, userID string, consented bool) error {
	list := m.consents[sessionID]
	for i, c := range list {
		if c.UserID == userID {
			list[i].Consented = consented
			m.consents[sessionID] = list
			return nil
		}
	}
	m.consents[sessionID] = append(list, models.RecordingConsent{
		SessionID: sessionID,
		UserID:    userID,
		Consented: consented,
	})
	return nil
}

func (m *mockTrustRepo) GetRecordingConsents(ctx context.Context, sessionID string) ([]models.RecordingConsent, error) {
	return m.consents[sessionID], nil
}

func (m *mockTrustRepo) CreateReport(ctx context.Context, report *models.Report) error {
	report.ID = "rep-1"
	m.reports = append(m.reports, *report)
	return nil
}

func (m *mockTrustRepo) GetReports(ctx context.Context, status string) ([]models.Report, error) {
	var list []models.Report
	for _, r := range m.reports {
		if status == "" || r.Status == status {
			list = append(list, r)
		}
	}
	return list, nil
}

func (m *mockTrustRepo) ResolveReport(ctx context.Context, reportID, status, resolvedBy string) error {
	for i, r := range m.reports {
		if r.ID == reportID {
			m.reports[i].Status = status
			m.reports[i].ResolvedBy = resolvedBy
			return nil
		}
	}
	return nil
}

func TestIDVerification(t *testing.T) {
	repo := newMockTrustRepo()
	uc := usecase.NewTrustUsecase(repo)
	ctx := context.Background()

	iv, err := uc.SubmitIDVerification(ctx, "user-1", domain.SubmitIDVerificationInput{
		DocumentURL: "https://docs.example.com/passport.jpg",
		DocType:     "passport",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if iv.Status != "pending" {
		t.Errorf("expected pending, got %s", iv.Status)
	}

	err = uc.ReviewIDVerification(ctx, "admin-1", iv.ID, "approved", "Valid ID")
	if err != nil {
		t.Fatalf("unexpected review error: %v", err)
	}
	if iv.Status != "approved" {
		t.Errorf("expected approved, got %s", iv.Status)
	}
}

func TestDisputeFlow(t *testing.T) {
	repo := newMockTrustRepo()
	uc := usecase.NewTrustUsecase(repo)
	ctx := context.Background()

	disp, err := uc.OpenDispute(ctx, "mentee-1", domain.OpenDisputeInput{
		SessionID: "sess-1",
		Reason:    "Mentor did not show up",
		Evidence:  "Waited 20 minutes in meeting room",
	})
	if err != nil {
		t.Fatalf("open dispute error: %v", err)
	}
	if disp.Status != "open" {
		t.Errorf("expected open, got %s", disp.Status)
	}

	err = uc.ResolveDispute(ctx, "admin-1", disp.ID, domain.ResolveDisputeInput{
		Status:      "resolved_mentee",
		AdminNote:   "Full refund issued",
		RefundCents: 5000,
	})
	if err != nil {
		t.Fatalf("resolve dispute error: %v", err)
	}

	updated, err := uc.GetDispute(ctx, disp.ID)
	if err != nil {
		t.Fatalf("get dispute error: %v", err)
	}
	if updated.Status != "resolved_mentee" || updated.RefundCents != 5000 {
		t.Errorf("unexpected updated dispute: %+v", updated)
	}
}

func TestRecordingConsent(t *testing.T) {
	repo := newMockTrustRepo()
	uc := usecase.NewTrustUsecase(repo)
	ctx := context.Background()

	_ = uc.SetRecordingConsent(ctx, "sess-1", "user-1", true)
	status, err := uc.GetRecordingConsentStatus(ctx, "sess-1")
	if err != nil {
		t.Fatalf("get consent error: %v", err)
	}
	if status.AllConsented {
		t.Error("expected AllConsented to be false when only 1 participant consented")
	}

	_ = uc.SetRecordingConsent(ctx, "sess-1", "user-2", true)
	status2, _ := uc.GetRecordingConsentStatus(ctx, "sess-1")
	if !status2.AllConsented {
		t.Error("expected AllConsented to be true when both participants consented")
	}
}

func TestAbuseReport(t *testing.T) {
	repo := newMockTrustRepo()
	uc := usecase.NewTrustUsecase(repo)
	ctx := context.Background()

	rep, err := uc.CreateReport(ctx, "user-1", domain.CreateReportInput{
		EntityType: "user",
		EntityID:   "user-2",
		Reason:     "Spamming unsolicited messages",
		Details:    "Sent multiple promotion links",
	})
	if err != nil {
		t.Fatalf("create report error: %v", err)
	}
	if rep.Status != "pending" {
		t.Errorf("expected pending, got %s", rep.Status)
	}

	reports, err := uc.GetAdminReports(ctx, "pending")
	if err != nil {
		t.Fatalf("get reports error: %v", err)
	}
	if len(reports) != 1 {
		t.Fatalf("expected 1 report, got %d", len(reports))
	}

	err = uc.ResolveReport(ctx, "admin-1", rep.ID, "resolved")
	if err != nil {
		t.Fatalf("resolve report error: %v", err)
	}
}
