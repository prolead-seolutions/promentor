package domain

import (
	"context"
	"time"

	"promentor/pkg/models"
)

// FeaturedMentorDTO is the response model for spotlight mentors.
type FeaturedMentorDTO struct {
	ID        string    `json:"id"`
	MentorID  string    `json:"mentor_id"`
	Category  string    `json:"category"`
	Rank      int       `json:"rank"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// CreatePackageInput contains parameters to create a new session package.
type CreatePackageInput struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	SessionCount int    `json:"session_count"`
	PriceCents   int64  `json:"price_cents"`
	Currency     string `json:"currency"`
	ValidityDays int    `json:"validity_days"`
}

// MarketplaceRepository defines data access for marketplace features.
type MarketplaceRepository interface {
	GetSpotlightMentors(ctx context.Context, category string) ([]models.FeaturedMentor, error)
	CreateFeaturedMentor(ctx context.Context, fm *models.FeaturedMentor) error

	CreatePackage(ctx context.Context, pkg *models.SessionPackage) error
	GetPackageByID(ctx context.Context, id string) (*models.SessionPackage, error)
	GetPackagesByMentorID(ctx context.Context, mentorID string) ([]models.SessionPackage, error)
	DeactivatePackage(ctx context.Context, packageID, mentorID string) error

	CreateCredit(ctx context.Context, credit *models.SessionCredit) error
	GetCreditsByUserID(ctx context.Context, userID string) ([]models.SessionCredit, error)
	DeductCredit(ctx context.Context, userID, mentorID string) error

	JoinWaitlist(ctx context.Context, menteeID, mentorID string) (*models.MentorWaitlist, error)
	LeaveWaitlist(ctx context.Context, menteeID, mentorID string) error
	GetWaitlistForMentor(ctx context.Context, mentorID string) ([]models.MentorWaitlist, error)
	NotifyNextWaitlist(ctx context.Context, mentorID string) (*models.MentorWaitlist, error)
}

// MarketplaceUsecase is the service interface for marketplace features.
type MarketplaceUsecase interface {
	GetSpotlightMentors(ctx context.Context, category string) ([]FeaturedMentorDTO, error)
	CreatePackage(ctx context.Context, mentorID string, input CreatePackageInput) (*models.SessionPackage, error)
	GetPackagesByMentor(ctx context.Context, mentorID string) ([]models.SessionPackage, error)
	DeactivatePackage(ctx context.Context, packageID, mentorID string) error
	BuyPackage(ctx context.Context, menteeID, packageID string) (*models.SessionCredit, error)
	GetUserCredits(ctx context.Context, userID string) ([]models.SessionCredit, error)
	JoinWaitlist(ctx context.Context, menteeID, mentorID string) (*models.MentorWaitlist, error)
	LeaveWaitlist(ctx context.Context, menteeID, mentorID string) error
	GetWaitlist(ctx context.Context, mentorID string) ([]models.MentorWaitlist, error)
}
