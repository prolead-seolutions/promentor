package models

import "time"

// FavoriteMentor records bookmarking of mentors by mentees.
type FavoriteMentor struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID  string `gorm:"type:uuid;not null;index:idx_mentee_mentor,unique"`
	MentorID  string `gorm:"type:uuid;not null;index:idx_mentee_mentor,unique"`
	CreatedAt time.Time
}

func (FavoriteMentor) TableName() string { return "favorite_mentors" }

// Badge defines platform achievements, credentials, and honors.
type Badge struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string `gorm:"size:100;not null;uniqueIndex"`
	Description string `gorm:"type:text"`
	Icon        string `gorm:"size:255"`
	CreatedAt   time.Time
}

func (Badge) TableName() string { return "badges" }

// MentorBadge maps badges awarded to mentors.
type MentorBadge struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID  string    `gorm:"type:uuid;not null;index:idx_mentor_badge,unique"`
	BadgeID   string    `gorm:"type:uuid;not null;index:idx_mentor_badge,unique"`
	AwardedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	AwardedBy string    `gorm:"type:uuid"`
}

func (MentorBadge) TableName() string { return "mentor_badges" }

// MentorRelationship records multi-session relationships and stats.
type MentorRelationship struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID        string `gorm:"type:uuid;not null;index:idx_rel_pair,unique"`
	MenteeID        string `gorm:"type:uuid;not null;index:idx_rel_pair,unique"`
	TotalSessions   int    `gorm:"default:0"`
	TotalSpendCents int64  `gorm:"default:0"`
	FirstSessionAt  *time.Time
	LastSessionAt   *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (MentorRelationship) TableName() string { return "mentor_relationships" }

// FeaturedMentor pins a mentor as a spotlight/featured listing for a category.
type FeaturedMentor struct {
	ID        string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID  string     `gorm:"type:uuid;not null;index"`
	Category  string     `gorm:"size:100;not null;index"`
	Rank      int        `gorm:"not null;default:0"`
	ExpiresAt *time.Time `gorm:"index"`
	CreatedBy string     `gorm:"type:uuid;not null"`
	CreatedAt time.Time
}

func (FeaturedMentor) TableName() string { return "featured_mentors" }

// SessionPackage defines a bundle of sessions sold by a mentor.
type SessionPackage struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MentorID     string    `gorm:"type:uuid;not null;index" json:"mentor_id"`
	Title        string    `gorm:"size:255;not null" json:"title"`
	Description  string    `gorm:"type:text" json:"description"`
	SessionCount int       `gorm:"not null;default:5" json:"session_count"`
	PriceCents   int64     `gorm:"not null" json:"price_cents"`
	Currency     string    `gorm:"size:8;not null;default:USD" json:"currency"`
	ValidityDays int       `gorm:"not null;default:90" json:"validity_days"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (SessionPackage) TableName() string { return "session_packages" }

// SessionCredit tracks purchased session credits in a ledger per user.
type SessionCredit struct {
	ID           string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID       string     `gorm:"type:uuid;not null;index" json:"user_id"`
	MentorID     string     `gorm:"type:uuid;not null;index" json:"mentor_id"` // Credits scoped to a specific mentor
	PackageID    string     `gorm:"type:uuid;not null" json:"package_id"`
	CreditsTotal int        `gorm:"not null;default:0" json:"credits_total"`
	CreditsUsed  int        `gorm:"not null;default:0" json:"credits_used"`
	ExpiresAt    *time.Time `gorm:"index" json:"expires_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (SessionCredit) TableName() string { return "session_credits" }

// MentorWaitlist queues mentees for a fully-booked mentor.
type MentorWaitlist struct {
	ID               string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID         string     `gorm:"type:uuid;not null;index:idx_waitlist_pair,unique"`
	MentorID         string     `gorm:"type:uuid;not null;index:idx_waitlist_pair,unique"`
	ReservationUntil *time.Time // Set when notified; slot held for 2h
	Status           string     `gorm:"size:32;default:waiting"` // 'waiting', 'notified', 'booked', 'expired'
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (MentorWaitlist) TableName() string { return "mentor_waitlists" }

// SessionFitScore stores the computed compatibility score between a mentor and mentee.
type SessionFitScore struct {
	ID         string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID   string  `gorm:"type:uuid;not null;index:idx_fit_pair,unique"`
	MenteeID   string  `gorm:"type:uuid;not null;index:idx_fit_pair,unique"`
	Score      float64 `gorm:"not null;default:0.0"` // cosine similarity, 0.0-1.0
	ComputedAt time.Time
}

func (SessionFitScore) TableName() string { return "session_fit_scores" }
