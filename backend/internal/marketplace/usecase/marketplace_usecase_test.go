package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"promentor/internal/marketplace/domain"
	"promentor/internal/marketplace/usecase"
	"promentor/pkg/models"
)

type mockMarketplaceRepo struct {
	spotlights []models.FeaturedMentor
	packages   map[string]*models.SessionPackage
	credits    map[string][]models.SessionCredit
	waitlists  map[string]*models.MentorWaitlist
}

func newMockMarketplaceRepo() *mockMarketplaceRepo {
	return &mockMarketplaceRepo{
		packages:  make(map[string]*models.SessionPackage),
		credits:   make(map[string][]models.SessionCredit),
		waitlists: make(map[string]*models.MentorWaitlist),
	}
}

func (m *mockMarketplaceRepo) GetSpotlightMentors(ctx context.Context, category string) ([]models.FeaturedMentor, error) {
	return m.spotlights, nil
}

func (m *mockMarketplaceRepo) CreateFeaturedMentor(ctx context.Context, fm *models.FeaturedMentor) error {
	m.spotlights = append(m.spotlights, *fm)
	return nil
}

func (m *mockMarketplaceRepo) CreatePackage(ctx context.Context, pkg *models.SessionPackage) error {
	pkg.ID = "pkg-123"
	m.packages[pkg.ID] = pkg
	return nil
}

func (m *mockMarketplaceRepo) GetPackageByID(ctx context.Context, id string) (*models.SessionPackage, error) {
	if pkg, ok := m.packages[id]; ok {
		return pkg, nil
	}
	return nil, errors.New("not found")
}

func (m *mockMarketplaceRepo) GetPackagesByMentorID(ctx context.Context, mentorID string) ([]models.SessionPackage, error) {
	var list []models.SessionPackage
	for _, p := range m.packages {
		if p.MentorID == mentorID {
			list = append(list, *p)
		}
	}
	return list, nil
}

func (m *mockMarketplaceRepo) DeactivatePackage(ctx context.Context, packageID, mentorID string) error {
	if pkg, ok := m.packages[packageID]; ok && pkg.MentorID == mentorID {
		pkg.IsActive = false
		return nil
	}
	return errors.New("not found")
}

func (m *mockMarketplaceRepo) CreateCredit(ctx context.Context, credit *models.SessionCredit) error {
	credit.ID = "cred-123"
	m.credits[credit.UserID] = append(m.credits[credit.UserID], *credit)
	return nil
}

func (m *mockMarketplaceRepo) GetCreditsByUserID(ctx context.Context, userID string) ([]models.SessionCredit, error) {
	return m.credits[userID], nil
}

func (m *mockMarketplaceRepo) DeductCredit(ctx context.Context, userID, mentorID string) error {
	return nil
}

func (m *mockMarketplaceRepo) JoinWaitlist(ctx context.Context, menteeID, mentorID string) (*models.MentorWaitlist, error) {
	wl := &models.MentorWaitlist{
		ID:       "wl-123",
		MenteeID: menteeID,
		MentorID: mentorID,
		Status:   "waiting",
	}
	m.waitlists[menteeID+":"+mentorID] = wl
	return wl, nil
}

func (m *mockMarketplaceRepo) LeaveWaitlist(ctx context.Context, menteeID, mentorID string) error {
	delete(m.waitlists, menteeID+":"+mentorID)
	return nil
}

func (m *mockMarketplaceRepo) GetWaitlistForMentor(ctx context.Context, mentorID string) ([]models.MentorWaitlist, error) {
	var list []models.MentorWaitlist
	for _, wl := range m.waitlists {
		if wl.MentorID == mentorID {
			list = append(list, *wl)
		}
	}
	return list, nil
}

func (m *mockMarketplaceRepo) NotifyNextWaitlist(ctx context.Context, mentorID string) (*models.MentorWaitlist, error) {
	return nil, nil
}

func TestGetSpotlightMentors(t *testing.T) {
	repo := newMockMarketplaceRepo()
	repo.spotlights = []models.FeaturedMentor{
		{ID: "fm-1", MentorID: "mentor-1", Category: "Engineering", Rank: 1},
	}
	uc := usecase.NewMarketplaceUsecase(repo)

	list, err := uc.GetSpotlightMentors(context.Background(), "Engineering")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 spotlight mentor, got %d", len(list))
	}
	if list[0].MentorID != "mentor-1" {
		t.Errorf("expected mentor-1, got %s", list[0].MentorID)
	}
}

func TestCreateAndBuyPackage(t *testing.T) {
	repo := newMockMarketplaceRepo()
	uc := usecase.NewMarketplaceUsecase(repo)
	ctx := context.Background()

	pkg, err := uc.CreatePackage(ctx, "mentor-1", domain.CreatePackageInput{
		Title:        "5-Session Career Mentorship",
		SessionCount: 5,
		PriceCents:   25000,
		ValidityDays: 60,
	})
	if err != nil {
		t.Fatalf("create package error: %v", err)
	}
	if pkg.ID == "" {
		t.Error("expected generated package ID")
	}

	credit, err := uc.BuyPackage(ctx, "mentee-1", pkg.ID)
	if err != nil {
		t.Fatalf("buy package error: %v", err)
	}
	if credit.CreditsTotal != 5 {
		t.Errorf("expected 5 credits total, got %d", credit.CreditsTotal)
	}
	if credit.CreditsUsed != 0 {
		t.Errorf("expected 0 credits used, got %d", credit.CreditsUsed)
	}
	if credit.ExpiresAt == nil || credit.ExpiresAt.Before(time.Now()) {
		t.Error("expected valid future expiration date")
	}

	credits, err := uc.GetUserCredits(ctx, "mentee-1")
	if err != nil {
		t.Fatalf("get user credits error: %v", err)
	}
	if len(credits) != 1 {
		t.Fatalf("expected 1 credit ledger record, got %d", len(credits))
	}
}

func TestWaitlist(t *testing.T) {
	repo := newMockMarketplaceRepo()
	uc := usecase.NewMarketplaceUsecase(repo)
	ctx := context.Background()

	wl, err := uc.JoinWaitlist(ctx, "mentee-1", "mentor-1")
	if err != nil {
		t.Fatalf("join waitlist error: %v", err)
	}
	if wl.Status != "waiting" {
		t.Errorf("expected status waiting, got %s", wl.Status)
	}

	// Should not be able to join own waitlist
	_, err = uc.JoinWaitlist(ctx, "mentor-1", "mentor-1")
	if err == nil {
		t.Error("expected error joining own waitlist, got nil")
	}

	list, err := uc.GetWaitlist(ctx, "mentor-1")
	if err != nil {
		t.Fatalf("get waitlist error: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 waitlist entry, got %d", len(list))
	}

	err = uc.LeaveWaitlist(ctx, "mentee-1", "mentor-1")
	if err != nil {
		t.Fatalf("leave waitlist error: %v", err)
	}

	listAfter, _ := uc.GetWaitlist(ctx, "mentor-1")
	if len(listAfter) != 0 {
		t.Errorf("expected 0 waitlist entries after leaving, got %d", len(listAfter))
	}
}
