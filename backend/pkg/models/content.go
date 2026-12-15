package models

import "time"

// Review represents a post-session rating and comment.
type Review struct {
	ID                  string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID           string `gorm:"type:uuid;not null;index:idx_session_reviewer,unique"`
	ReviewerID          string `gorm:"type:uuid;not null;index:idx_session_reviewer,unique"`
	RevieweeID          string `gorm:"type:uuid;not null;index"`
	Rating              int    `gorm:"not null;check:rating >= 1 AND rating <= 5"`
	RatingCommunication int    `gorm:"default:5"`
	RatingExpertise     int    `gorm:"default:5"`
	RatingPreparedness  int    `gorm:"default:5"`
	RatingValue         int    `gorm:"default:5"`
	Comment             string `gorm:"type:text"`
	MentorReply         string `gorm:"type:text"`
	MentorRepliedAt     *time.Time
	IsVerified          bool   `gorm:"default:true"`
	VideoTestimonialURL string `gorm:"size:512"`
	IsFlagged           bool   `gorm:"default:false"`
	FlagReason          string `gorm:"type:text"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (Review) TableName() string { return "reviews" }

// ResponseTemplate provides curated canned replies with vector embeddings for vector matching.
type ResponseTemplate struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Category        string `gorm:"size:64;not null;index"`
	Title           string `gorm:"size:255;not null"`
	TemplateText    string `gorm:"type:text;not null"`
	EmbeddingVector string `gorm:"type:text"` // Serialized vector representation for pgvector
	CreatedAt       time.Time
}

func (ResponseTemplate) TableName() string { return "response_templates" }

// Content represents an article, workshop, or discussion post.
type Content struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorID   string `gorm:"type:uuid;not null;index"`
	Title      string `gorm:"size:255;not null"`
	Body       string `gorm:"type:text;not null"`
	Type       string `gorm:"size:50;not null;default:article"` // 'article', 'discussion', 'webinar', 'workshop'
	Category   string `gorm:"size:100;default:general;index"`
	Tags       string `gorm:"size:255"`
	LikesCount int    `gorm:"default:0"`
	IsFlagged  bool   `gorm:"default:false"`
	FlagReason string `gorm:"type:text"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (Content) TableName() string { return "content" }

// ContentSeries groups ordered articles/workshops into courses or roadmaps.
type ContentSeries struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorID    string `gorm:"type:uuid;not null;index"`
	Title       string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`
	Slug        string `gorm:"size:255;not null;uniqueIndex"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (ContentSeries) TableName() string { return "content_series" }

// SeriesItem maps content items into a series in ordered sequence.
type SeriesItem struct {
	ID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SeriesID   string    `gorm:"type:uuid;not null;index:idx_series_content,unique"`
	ContentID  string    `gorm:"type:uuid;not null;index:idx_series_content,unique"`
	OrderIndex int       `gorm:"not null;default:0"`
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SeriesItem) TableName() string { return "series_items" }

// ContentBookmark tracks saved articles and workshops for users.
type ContentBookmark struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index:idx_user_content_bm,unique"`
	ContentID string    `gorm:"type:uuid;not null;index:idx_user_content_bm,unique"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (ContentBookmark) TableName() string { return "content_bookmarks" }

// ContentLike records upvotes on content items.
type ContentLike struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index:idx_user_content_like,unique"`
	ContentID string    `gorm:"type:uuid;not null;index:idx_user_content_like,unique"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (ContentLike) TableName() string { return "content_likes" }

// Comment represents a reply or discussion on a Content item.
type Comment struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ContentID string `gorm:"type:uuid;not null;index"`
	AuthorID  string `gorm:"type:uuid;not null;index"`
	Body      string `gorm:"type:text;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Comment) TableName() string { return "comments" }

// Question represents a community Q&A question post.
type Question struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorID  string `gorm:"type:uuid;not null;index"`
	Title     string `gorm:"size:255;not null"`
	Body      string `gorm:"type:text;not null"`
	Tags      string `gorm:"size:255"`
	Upvotes   int    `gorm:"default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Question) TableName() string { return "questions" }

// Answer represents a community answer to a Question.
type Answer struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	QuestionID string `gorm:"type:uuid;not null;index"`
	AuthorID   string `gorm:"type:uuid;not null;index"`
	Body       string `gorm:"type:text;not null"`
	IsAccepted bool   `gorm:"default:false"`
	Upvotes    int    `gorm:"default:0"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (Answer) TableName() string { return "answers" }

// ContentVector stores per-content-item embeddings for personalised feed ranking.
type ContentVector struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ContentID       string `gorm:"type:uuid;not null;uniqueIndex"`
	EmbeddingVector string `gorm:"type:text;not null"` // pgvector-format serialized vector
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (ContentVector) TableName() string { return "content_vectors" }

// ContentView tracks unique per-user content views for analytics.
type ContentView struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ContentID string    `gorm:"type:uuid;not null;index:idx_cv_user_content"`
	UserID    string    `gorm:"type:uuid;index:idx_cv_user_content"`
	ViewedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (ContentView) TableName() string { return "content_views" }

// SkillTree represents a categorized visual mastery path.
type SkillTree struct {
	ID          string      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title       string      `gorm:"size:128;not null"`
	Domain      string      `gorm:"size:64;index;not null"`
	Category    string      `gorm:"size:64"`
	Description string      `gorm:"type:text"`
	IconURL     string      `gorm:"size:512"`
	CreatedAt   time.Time   `gorm:"default:CURRENT_TIMESTAMP"`
	Nodes       []SkillNode `gorm:"foreignKey:TreeID;constraint:OnDelete:CASCADE"`
}

func (SkillTree) TableName() string { return "skill_trees" }

// SkillNode represents an individual milestone node in a skill tree.
type SkillNode struct {
	ID             string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TreeID         string    `gorm:"type:uuid;not null;index"`
	Title          string    `gorm:"size:128;not null"`
	Description    string    `gorm:"type:text"`
	ParentNodeID   *string   `gorm:"type:uuid;index"`
	PointsRequired int       `gorm:"default:100"`
	RequiredXP     int       `gorm:"default:100"`
	ResourceURL    string    `gorm:"size:512"`
	BadgeAwarded   string    `gorm:"size:128"`
	OrderIndex     int       `gorm:"default:0"`
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SkillNode) TableName() string { return "skill_nodes" }

// UserSkillProgress tracks a mentee's status on an individual skill node.
type UserSkillProgress struct {
	ID          string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string  `gorm:"type:uuid;not null;uniqueIndex:idx_user_skill_node"`
	NodeID      string  `gorm:"type:uuid;not null;uniqueIndex:idx_user_skill_node"`
	Status      string  `gorm:"size:32;not null;default:'in_progress'"` // 'locked', 'in_progress', 'mastered', 'completed'
	Score       int     `gorm:"default:0"`
	EndorsedBy  *string `gorm:"type:uuid"`
	CompletedAt *time.Time
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (UserSkillProgress) TableName() string { return "user_skill_progresses" }

// StudyCircle represents a collaborative cohort of mentees.
type StudyCircle struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string    `gorm:"size:128;not null"`
	Topic       string    `gorm:"size:128;not null"`
	Description string    `gorm:"type:text"`
	MaxMembers  int       `gorm:"default:10"`
	CreatorID   string    `gorm:"type:uuid;not null;index"`
	IsPrivate   bool      `gorm:"default:false"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (StudyCircle) TableName() string { return "study_circles" }

// CircleMember maps users to study circles.
type CircleMember struct {
	CircleID string    `gorm:"type:uuid;primaryKey"`
	UserID   string    `gorm:"type:uuid;primaryKey"`
	Role     string    `gorm:"size:32;default:'member'"`
	JoinedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CircleMember) TableName() string { return "circle_members" }

// SkillAssessment represents a benchmark skill test or coding quiz.
type SkillAssessment struct {
	ID                  string               `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatorID           string               `gorm:"type:uuid;not null;index"`
	Title               string               `gorm:"size:128;not null"`
	Description         string               `gorm:"type:text"`
	SkillCategory       string               `gorm:"size:64;not null;index"`
	Difficulty          string               `gorm:"size:32;not null;default:'intermediate'"` // 'beginner', 'intermediate', 'advanced'
	TimeLimitMinutes    int                  `gorm:"default:30"`
	PassingScorePercent int                  `gorm:"default:70"`
	IsActive            bool                 `gorm:"default:true"`
	CreatedAt           time.Time            `gorm:"default:CURRENT_TIMESTAMP"`
	Questions           []AssessmentQuestion `gorm:"foreignKey:AssessmentID;constraint:OnDelete:CASCADE"`
}

func (SkillAssessment) TableName() string { return "skill_assessments" }

// AssessmentQuestion represents a single question in a skill assessment quiz.
type AssessmentQuestion struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AssessmentID  string    `gorm:"type:uuid;not null;index"`
	QuestionText  string    `gorm:"type:text;not null"`
	OptionA       string    `gorm:"type:text;not null"`
	OptionB       string    `gorm:"type:text;not null"`
	OptionC       string    `gorm:"type:text"`
	OptionD       string    `gorm:"type:text"`
	CorrectOption string    `gorm:"size:4;not null"` // "A", "B", "C", "D"
	Explanation   string    `gorm:"type:text"`
	Points        int       `gorm:"default:1"`
	OrderIndex    int       `gorm:"default:0"`
	CreatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (AssessmentQuestion) TableName() string { return "assessment_questions" }

// UserAssessmentAttempt records a user's attempt on a benchmark assessment.
type UserAssessmentAttempt struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AssessmentID string    `gorm:"type:uuid;not null;index"`
	UserID       string    `gorm:"type:uuid;not null;index"`
	ScorePercent int       `gorm:"not null"`
	PointsScored int       `gorm:"not null"`
	TotalPoints  int       `gorm:"not null"`
	IsPassed     bool      `gorm:"not null"`
	AnswersJSON  string    `gorm:"type:text"` // Serialized map[questionID]selectedOption
	CompletedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (UserAssessmentAttempt) TableName() string { return "user_assessment_attempts" }

// PageSection stores dynamic content, copy, CTAs, and layout configuration for public pages.
type PageSection struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PageKey     string    `gorm:"size:64;not null;index:idx_page_section" json:"page_key"`
	SectionKey  string    `gorm:"size:64;not null;index:idx_page_section" json:"section_key"`
	Title       string    `gorm:"size:255" json:"title"`
	Subtitle    string    `gorm:"type:text" json:"subtitle"`
	Kicker      string    `gorm:"size:128" json:"kicker"`
	Badge       string    `gorm:"size:128" json:"badge"`
	ContentJSON string    `gorm:"type:text" json:"content_json"`
	OrderIndex  int       `gorm:"default:0" json:"order_index"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (PageSection) TableName() string { return "page_sections" }
