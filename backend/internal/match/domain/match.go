package domain

import (
	"context"
	"promentor/pkg/models"
	"time"
)

type Mentor struct {
	ID              string  `json:"id"`
	UserID          string  `json:"user_id"`
	FirstName       string  `json:"first_name"`
	LastName        string  `json:"last_name"`
	Bio             string  `json:"bio"`
	AvatarURL       string  `json:"avatar_url,omitempty"`
	Industry        string  `json:"industry"`
	ExperienceLevel string  `json:"experience_level"`
	Skills          string  `json:"skills"`
	HourlyRateCents int64   `json:"hourly_rate_cents"`
	Timezone        string  `json:"timezone"`
	Languages       string  `json:"languages"`
	AverageRating   float64 `json:"average_rating"`
	ReviewCount     int     `json:"review_count"`
	MatchScore        int     `json:"match_score,omitempty"`
	IsFavorite        bool    `json:"is_favorite,omitempty"`
	PurpleBadgeActive bool    `json:"purple_badge_active"`
	Badges            []Badge `json:"badges,omitempty"`
}

type Badge struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Icon        string     `json:"icon"`
	AwardedAt   *time.Time `json:"awarded_at,omitempty"`
}

type SearchCriteria struct {
	Query              string  `json:"query"`
	Industry           string  `json:"industry"`
	ExperienceLevel    string  `json:"experience_level"`
	Skills             string  `json:"skills"`
	MinRating          float64 `json:"min_rating"`
	MaxHourlyRateCents int64   `json:"max_hourly_rate_cents"`
	Language           string  `json:"language"`
	Timezone           string  `json:"timezone"`
	MenteeID           string  `json:"-"`
	UseVector          bool    `json:"use_vector,omitempty"`
	GoalText           string  `json:"goal_text,omitempty"`
	// Pagination
	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
}

type GuidedSearchRequest struct {
	GoalDescription string `json:"goal_description"`
	TargetIndustry  string `json:"target_industry"`
	MaxBudgetHourly int64  `json:"max_budget_hourly_cents"`
	TargetTimeline  string `json:"target_timeline"`
	Language        string `json:"language"`
}

type MentorCalendarSlot struct {
	DayOfWeek int    `json:"day_of_week"`
	DayName   string `json:"day_name"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	IsBooked  bool   `json:"is_booked"`
}

type MentorRelationship struct {
	MentorID        string     `json:"mentor_id"`
	MenteeID        string     `json:"mentee_id"`
	TotalSessions   int        `json:"total_sessions"`
	TotalSpendCents int64      `json:"total_spend_cents"`
	FirstSessionAt  *time.Time `json:"first_session_at,omitempty"`
	LastSessionAt   *time.Time `json:"last_session_at,omitempty"`
}

type MatchResult struct {
	Mentors []Mentor `json:"mentors"`
	Total   int      `json:"total"`
}

// Skill Trees
type SkillNodeDTO struct {
	ID           string `json:"id"`
	TreeID       string `json:"tree_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	OrderIndex   int    `json:"order_index"`
	ParentNodeID string `json:"parent_node_id,omitempty"`
	RequiredXP   int    `json:"required_xp"`
	ResourceURL  string `json:"resource_url,omitempty"`
	Status       string `json:"status"` // "locked", "in_progress", "completed"
}

type SkillTreeDTO struct {
	ID             string         `json:"id"`
	Title          string         `json:"title"`
	Domain         string         `json:"domain"`
	Description    string         `json:"description"`
	Nodes          []SkillNodeDTO `json:"nodes"`
	TotalNodes     int            `json:"total_nodes"`
	CompletedNodes int            `json:"completed_nodes"`
	ProgressPct    int            `json:"progress_pct"`
}

type CreateSkillTreeRequest struct {
	Title       string                   `json:"title"`
	Domain      string                   `json:"domain"`
	Description string                   `json:"description"`
	Nodes       []CreateSkillNodeRequest `json:"nodes"`
}

type CreateSkillNodeRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	OrderIndex   int    `json:"order_index"`
	ParentNodeID string `json:"parent_node_id,omitempty"`
	RequiredXP   int    `json:"required_xp"`
	ResourceURL  string `json:"resource_url,omitempty"`
}

type UpdateNodeProgressRequest struct {
	Status string `json:"status"` // "in_progress", "completed"
}

// Study Circles
type StudyCircleDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Topic       string    `json:"topic"`
	Description string    `json:"description"`
	CreatorID   string    `json:"creator_id"`
	MaxMembers  int       `json:"max_members"`
	MemberCount int       `json:"member_count"`
	IsPrivate   bool      `json:"is_private"`
	Joined      bool      `json:"joined,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateStudyCircleRequest struct {
	Name        string `json:"name"`
	Topic       string `json:"topic"`
	Description string `json:"description"`
	MaxMembers  int    `json:"max_members"`
	IsPrivate   bool   `json:"is_private"`
}

type CircleMemberDTO struct {
	ID       string    `json:"id"`
	CircleID string    `json:"circle_id"`
	UserID   string    `json:"user_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type MatchRepository interface {
	SearchMentors(ctx context.Context, criteria SearchCriteria) ([]Mentor, error)
	AddFavorite(ctx context.Context, menteeID, mentorID string) error
	RemoveFavorite(ctx context.Context, menteeID, mentorID string) error
	GetFavorites(ctx context.Context, menteeID string) ([]Mentor, error)
	IsFavorite(ctx context.Context, menteeID, mentorID string) (bool, error)
	GetMentorBadges(ctx context.Context, mentorID string) ([]Badge, error)
	AwardBadge(ctx context.Context, mentorID, badgeID, awardedBy string) error
	ListAllBadges(ctx context.Context) ([]Badge, error)
	GetRelationship(ctx context.Context, mentorID, menteeID string) (*MentorRelationship, error)
	UpdateRelationship(ctx context.Context, mentorID, menteeID string, spendDelta int64) error
	GetMentorCalendar(ctx context.Context, mentorID string) ([]MentorCalendarSlot, error)

	// Skill Trees
	CreateSkillTree(ctx context.Context, tree *models.SkillTree, nodes []models.SkillNode) error
	ListSkillTrees(ctx context.Context, domainFilter string) ([]models.SkillTree, error)
	GetSkillTree(ctx context.Context, treeID string) (*models.SkillTree, []models.SkillNode, error)
	GetUserSkillProgress(ctx context.Context, userID, treeID string) ([]models.UserSkillProgress, error)
	UpdateNodeProgress(ctx context.Context, userID, nodeID, status string) error

	// Study Circles
	CreateStudyCircle(ctx context.Context, circle *models.StudyCircle) error
	ListStudyCircles(ctx context.Context, topic string) ([]models.StudyCircle, error)
	GetStudyCircleByID(ctx context.Context, id string) (*models.StudyCircle, error)
	JoinStudyCircle(ctx context.Context, member *models.CircleMember) error
	LeaveStudyCircle(ctx context.Context, circleID, userID string) error
	GetCircleMembers(ctx context.Context, circleID string) ([]models.CircleMember, error)
	IsCircleMember(ctx context.Context, circleID, userID string) (bool, error)
	GetCircleMemberCount(ctx context.Context, circleID string) (int, error)
}

type MatchUsecase interface {
	GetMatchingMentors(ctx context.Context, criteria SearchCriteria) ([]Mentor, error)
	AddFavorite(ctx context.Context, menteeID, mentorID string) error
	RemoveFavorite(ctx context.Context, menteeID, mentorID string) error
	GetFavorites(ctx context.Context, menteeID string) ([]Mentor, error)
	GuidedGoalSearch(ctx context.Context, req GuidedSearchRequest) ([]Mentor, error)
	GetMentorBadges(ctx context.Context, mentorID string) ([]Badge, error)
	AwardBadge(ctx context.Context, mentorID, badgeID, awardedBy string) error
	ListBadges(ctx context.Context) ([]Badge, error)
	GetRelationship(ctx context.Context, mentorID, menteeID string) (*MentorRelationship, error)
	GetMentorCalendar(ctx context.Context, mentorID string) ([]MentorCalendarSlot, error)

	// Skill Trees
	CreateSkillTree(ctx context.Context, req *CreateSkillTreeRequest) (*SkillTreeDTO, error)
	ListSkillTrees(ctx context.Context, userID, domainFilter string) ([]SkillTreeDTO, error)
	GetSkillTree(ctx context.Context, userID, treeID string) (*SkillTreeDTO, error)
	UpdateNodeProgress(ctx context.Context, userID, nodeID string, req *UpdateNodeProgressRequest) error

	// Study Circles
	CreateStudyCircle(ctx context.Context, userID string, req *CreateStudyCircleRequest) (*StudyCircleDTO, error)
	ListStudyCircles(ctx context.Context, userID, topic string) ([]StudyCircleDTO, error)
	JoinStudyCircle(ctx context.Context, userID, circleID string) error
	LeaveStudyCircle(ctx context.Context, userID, circleID string) error
	GetCircleMembers(ctx context.Context, circleID string) ([]CircleMemberDTO, error)
}
