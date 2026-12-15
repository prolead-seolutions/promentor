package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"promentor/internal/marketplace/domain"
	"promentor/pkg/models"
)

type postgresMarketplaceRepo struct {
	db *gorm.DB
}

func NewPostgresMarketplaceRepo(db *gorm.DB) domain.MarketplaceRepository {
	return &postgresMarketplaceRepo{db: db}
}

func (r *postgresMarketplaceRepo) GetSpotlightMentors(ctx context.Context, category string) ([]models.FeaturedMentor, error) {
	var list []models.FeaturedMentor
	query := r.db.WithContext(ctx).Where("expires_at IS NULL OR expires_at > ?", time.Now())
	if category != "" {
		query = query.Where("category = ?", category)
	}
	err := query.Order("rank ASC, created_at DESC").Find(&list).Error
	return list, err
}

func (r *postgresMarketplaceRepo) CreateFeaturedMentor(ctx context.Context, fm *models.FeaturedMentor) error {
	return r.db.WithContext(ctx).Create(fm).Error
}

func (r *postgresMarketplaceRepo) CreatePackage(ctx context.Context, pkg *models.SessionPackage) error {
	return r.db.WithContext(ctx).Create(pkg).Error
}

func (r *postgresMarketplaceRepo) GetPackageByID(ctx context.Context, id string) (*models.SessionPackage, error) {
	var pkg models.SessionPackage
	err := r.db.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *postgresMarketplaceRepo) GetPackagesByMentorID(ctx context.Context, mentorID string) ([]models.SessionPackage, error) {
	var pkgs []models.SessionPackage
	err := r.db.WithContext(ctx).Where("mentor_id = ? AND is_active = ?", mentorID, true).
		Order("price_cents ASC").Find(&pkgs).Error
	return pkgs, err
}

func (r *postgresMarketplaceRepo) DeactivatePackage(ctx context.Context, packageID, mentorID string) error {
	res := r.db.WithContext(ctx).Model(&models.SessionPackage{}).
		Where("id = ? AND mentor_id = ?", packageID, mentorID).
		Update("is_active", false)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("package not found or unauthorized")
	}
	return nil
}

func (r *postgresMarketplaceRepo) CreateCredit(ctx context.Context, credit *models.SessionCredit) error {
	return r.db.WithContext(ctx).Create(credit).Error
}

func (r *postgresMarketplaceRepo) GetCreditsByUserID(ctx context.Context, userID string) ([]models.SessionCredit, error) {
	var credits []models.SessionCredit
	err := r.db.WithContext(ctx).Where("user_id = ? AND credits_used < credits_total AND (expires_at IS NULL OR expires_at > ?)", userID, time.Now()).
		Find(&credits).Error
	return credits, err
}

func (r *postgresMarketplaceRepo) DeductCredit(ctx context.Context, userID, mentorID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var credit models.SessionCredit
		err := tx.
			Where("user_id = ? AND mentor_id = ? AND credits_used < credits_total AND (expires_at IS NULL OR expires_at > ?)", userID, mentorID, time.Now().UTC()).
			Order("expires_at ASC").
			First(&credit).Error
		if err != nil {
			return errors.New("no valid credits available for this mentor")
		}

		res := tx.Model(&models.SessionCredit{}).
			Where("id = ? AND credits_used < credits_total", credit.ID).
			UpdateColumn("credits_used", gorm.Expr("credits_used + 1"))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("no valid credits available for this mentor")
		}
		return nil
	})
}

func (r *postgresMarketplaceRepo) JoinWaitlist(ctx context.Context, menteeID, mentorID string) (*models.MentorWaitlist, error) {
	wl := &models.MentorWaitlist{
		MenteeID: menteeID,
		MentorID: mentorID,
		Status:   "waiting",
	}
	err := r.db.WithContext(ctx).Where("mentee_id = ? AND mentor_id = ?", menteeID, mentorID).
		Assign(models.MentorWaitlist{Status: "waiting"}).
		FirstOrCreate(wl).Error
	return wl, err
}

func (r *postgresMarketplaceRepo) LeaveWaitlist(ctx context.Context, menteeID, mentorID string) error {
	return r.db.WithContext(ctx).Where("mentee_id = ? AND mentor_id = ?", menteeID, mentorID).
		Delete(&models.MentorWaitlist{}).Error
}

func (r *postgresMarketplaceRepo) GetWaitlistForMentor(ctx context.Context, mentorID string) ([]models.MentorWaitlist, error) {
	var list []models.MentorWaitlist
	err := r.db.WithContext(ctx).Where("mentor_id = ? AND status = ?", mentorID, "waiting").
		Order("created_at ASC").Find(&list).Error
	return list, err
}

func (r *postgresMarketplaceRepo) NotifyNextWaitlist(ctx context.Context, mentorID string) (*models.MentorWaitlist, error) {
	var next models.MentorWaitlist
	err := r.db.WithContext(ctx).Where("mentor_id = ? AND status = ?", mentorID, "waiting").
		Order("created_at ASC").First(&next).Error
	if err != nil {
		return nil, err
	}
	holdUntil := time.Now().Add(2 * time.Hour)
	next.Status = "notified"
	next.ReservationUntil = &holdUntil
	if err := r.db.WithContext(ctx).Save(&next).Error; err != nil {
		return nil, err
	}
	return &next, nil
}
