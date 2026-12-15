package usecase

import (
	"context"
	"errors"
	"time"

	"promentor/internal/marketplace/domain"
	"promentor/pkg/models"
)

type marketplaceUsecase struct {
	repo domain.MarketplaceRepository
}

func NewMarketplaceUsecase(repo domain.MarketplaceRepository) domain.MarketplaceUsecase {
	return &marketplaceUsecase{repo: repo}
}

func (u *marketplaceUsecase) GetSpotlightMentors(ctx context.Context, category string) ([]domain.FeaturedMentorDTO, error) {
	mentors, err := u.repo.GetSpotlightMentors(ctx, category)
	if err != nil {
		return nil, err
	}
	dtos := make([]domain.FeaturedMentorDTO, 0, len(mentors))
	for _, m := range mentors {
		dtos = append(dtos, domain.FeaturedMentorDTO{
			ID:        m.ID,
			MentorID:  m.MentorID,
			Category:  m.Category,
			Rank:      m.Rank,
			ExpiresAt: m.ExpiresAt,
		})
	}
	return dtos, nil
}

func (u *marketplaceUsecase) CreatePackage(ctx context.Context, mentorID string, input domain.CreatePackageInput) (*models.SessionPackage, error) {
	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if input.SessionCount <= 0 {
		input.SessionCount = 5
	}
	if input.PriceCents <= 0 {
		return nil, errors.New("price_cents must be positive")
	}
	if input.Currency == "" {
		input.Currency = "USD"
	}
	if input.ValidityDays <= 0 {
		input.ValidityDays = 90
	}

	pkg := &models.SessionPackage{
		MentorID:     mentorID,
		Title:        input.Title,
		Description:  input.Description,
		SessionCount: input.SessionCount,
		PriceCents:   input.PriceCents,
		Currency:     input.Currency,
		ValidityDays: input.ValidityDays,
		IsActive:     true,
	}

	if err := u.repo.CreatePackage(ctx, pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

func (u *marketplaceUsecase) GetPackagesByMentor(ctx context.Context, mentorID string) ([]models.SessionPackage, error) {
	return u.repo.GetPackagesByMentorID(ctx, mentorID)
}

func (u *marketplaceUsecase) DeactivatePackage(ctx context.Context, packageID, mentorID string) error {
	return u.repo.DeactivatePackage(ctx, packageID, mentorID)
}

func (u *marketplaceUsecase) BuyPackage(ctx context.Context, menteeID, packageID string) (*models.SessionCredit, error) {
	pkg, err := u.repo.GetPackageByID(ctx, packageID)
	if err != nil || !pkg.IsActive {
		return nil, errors.New("package not found or inactive")
	}
	if menteeID == pkg.MentorID {
		return nil, errors.New("cannot purchase your own package")
	}

	var expiresAt *time.Time
	if pkg.ValidityDays > 0 {
		t := time.Now().AddDate(0, 0, pkg.ValidityDays)
		expiresAt = &t
	}

	credit := &models.SessionCredit{
		UserID:       menteeID,
		MentorID:     pkg.MentorID,
		PackageID:    pkg.ID,
		CreditsTotal: pkg.SessionCount,
		CreditsUsed:  0,
		ExpiresAt:    expiresAt,
	}

	if err := u.repo.CreateCredit(ctx, credit); err != nil {
		return nil, err
	}
	return credit, nil
}

func (u *marketplaceUsecase) GetUserCredits(ctx context.Context, userID string) ([]models.SessionCredit, error) {
	return u.repo.GetCreditsByUserID(ctx, userID)
}

func (u *marketplaceUsecase) JoinWaitlist(ctx context.Context, menteeID, mentorID string) (*models.MentorWaitlist, error) {
	if menteeID == mentorID {
		return nil, errors.New("cannot join waitlist for yourself")
	}
	return u.repo.JoinWaitlist(ctx, menteeID, mentorID)
}

func (u *marketplaceUsecase) LeaveWaitlist(ctx context.Context, menteeID, mentorID string) error {
	return u.repo.LeaveWaitlist(ctx, menteeID, mentorID)
}

func (u *marketplaceUsecase) GetWaitlist(ctx context.Context, mentorID string) ([]models.MentorWaitlist, error) {
	return u.repo.GetWaitlistForMentor(ctx, mentorID)
}
