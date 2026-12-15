package models

import (
	"time"

	"gorm.io/gorm"
)

// Availability represents a mentor's recurring weekly availability slot.
type Availability struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID  string `gorm:"type:uuid;not null;index"`
	DayOfWeek int    `gorm:"not null"` // 0=Sunday … 6=Saturday
	StartTime string `gorm:"type:time;not null"`
	EndTime   string `gorm:"type:time;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Availability) TableName() string { return "availability" }

// AvailabilitySetting stores governor and calendar preferences for a mentor.
type AvailabilitySetting struct {
	ID                 string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID           string `gorm:"type:uuid;not null;uniqueIndex"`
	Timezone           string `gorm:"size:64;default:UTC"`
	MinNoticeHours     int    `gorm:"default:24"`
	BookingWindowWeeks int    `gorm:"default:4"`
	MaxPerDay          int    `gorm:"default:3"`
	BufferMinutes      int    `gorm:"default:15"`
	IsAcceptingMentees bool   `gorm:"default:true"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (AvailabilitySetting) TableName() string { return "availability_settings" }

// AvailabilityOverride stores date-specific blackout dates or custom hours (e.g. vacation, holidays).
type AvailabilityOverride struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID      string `gorm:"type:uuid;not null;index:idx_avail_override"`
	Date          string `gorm:"type:date;not null;index:idx_avail_override"` // YYYY-MM-DD
	IsUnavailable bool   `gorm:"default:true"`
	StartTime     string `gorm:"size:16"`
	EndTime       string `gorm:"size:16"`
	Reason        string `gorm:"size:255"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (AvailabilityOverride) TableName() string { return "availability_overrides" }

// Session represents a scheduled mentorship session.
type Session struct {
	ID                 string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID           string `gorm:"type:uuid;not null;index"`
	MentorID           string `gorm:"type:uuid;not null;index"`
	SessionDate        string `gorm:"type:date;not null;index:idx_mentor_date_time"`
	StartTime          string `gorm:"type:time;not null;index:idx_mentor_date_time"`
	EndTime            string `gorm:"type:time;not null;index:idx_mentor_date_time"`
	Timezone           string `gorm:"size:64;default:UTC"`
	Status             string `gorm:"not null;default:pending;index"`   // 'pending', 'scheduled', 'completed', 'cancelled', 'rescheduled'
	BookingStatus      string `gorm:"size:32;default:pending_approval"` // 'confirmed', 'pending_approval', 'rejected'
	IsInstantBook      bool   `gorm:"default:false"`
	IsIntro            bool   `gorm:"default:false"`
	IntroRateCents     int64  `gorm:"default:0"`
	Topic              string `gorm:"size:255"`
	Notes              string `gorm:"type:text"`
	MeetingLink        string `gorm:"size:255"`
	RecordingURL       string `gorm:"size:512"`
	CancellationReason string `gorm:"type:text"`
	CancelledAt        *time.Time
	RefundAmountCents  int64   `gorm:"default:0"`
	RescheduledFromID  *string `gorm:"type:uuid"`
	RescheduleReason   string  `gorm:"type:text"`
	Capacity           int     `gorm:"default:1"`
	BufferMinutes      int     `gorm:"default:0"`
	IsRecurring        bool    `gorm:"default:false"`
	RecurringGroupID   *string `gorm:"type:uuid;index"`
	GoalStatus         string  `gorm:"size:64;default:pending"`
	IsReminded         bool    `gorm:"default:false;index"`
	ReminderSentAt     *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (Session) TableName() string { return "sessions" }

func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.RescheduledFromID != nil && *s.RescheduledFromID == "" {
		s.RescheduledFromID = nil
	}
	if s.RecurringGroupID != nil && *s.RecurringGroupID == "" {
		s.RecurringGroupID = nil
	}
	return nil
}

func (s *Session) BeforeSave(tx *gorm.DB) error {
	if s.RescheduledFromID != nil && *s.RescheduledFromID == "" {
		s.RescheduledFromID = nil
	}
	if s.RecurringGroupID != nil && *s.RecurringGroupID == "" {
		s.RecurringGroupID = nil
	}
	return nil
}

// SessionParticipant supports group / cohort sessions.
type SessionParticipant struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string    `gorm:"type:uuid;not null;index"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	Status    string    `gorm:"size:32;not null;default:registered"` // 'registered', 'attended', 'cancelled'
	JoinedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SessionParticipant) TableName() string { return "session_participants" }

// RecurringSession tracks recurring scheduled session series.
type RecurringSession struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID    string `gorm:"type:uuid;not null;index"`
	MenteeID    string `gorm:"type:uuid;not null;index"`
	DayOfWeek   int    `gorm:"not null"`
	StartTime   string `gorm:"type:time;not null"`
	EndTime     string `gorm:"type:time;not null"`
	TotalWeeks  int    `gorm:"not null"`
	CurrentWeek int    `gorm:"default:1"`
	Status      string `gorm:"size:32;not null;default:active"` // 'active', 'completed', 'cancelled'
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (RecurringSession) TableName() string { return "recurring_sessions" }

// SessionGoal tracks objectives agreed for a mentorship session.
type SessionGoal struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID   string `gorm:"type:uuid;not null;index"`
	GoalText    string `gorm:"type:text;not null"`
	MenteeScore int    `gorm:"default:0"` // 1-5 score post-session
	MentorScore int    `gorm:"default:0"` // 1-5 score post-session
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (SessionGoal) TableName() string { return "session_goals" }

// SessionPrework stores pre-session agendas, documents, and questions.
type SessionPrework struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID  string `gorm:"type:uuid;not null;uniqueIndex"`
	AgendaJSON string `gorm:"type:text"`
	Notes      string `gorm:"type:text"`
	Status     string `gorm:"size:32;default:draft"` // 'draft', 'submitted', 'reviewed'
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (SessionPrework) TableName() string { return "session_preworks" }

// SessionNote stores shared collaborative notes during/after sessions.
type SessionNote struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string `gorm:"type:uuid;not null;index"`
	AuthorID  string `gorm:"type:uuid;not null;index"`
	Content   string `gorm:"type:text;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (SessionNote) TableName() string { return "session_notes" }

// SessionVector stores dense vector representations of notes and key topics for pgvector search.
type SessionVector struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID       string `gorm:"type:uuid;not null;index"`
	ChunkText       string `gorm:"type:text;not null"`
	EmbeddingVector string `gorm:"type:text;not null"` // Serialized vector or pgvector vector column
	CreatedAt       time.Time
}

func (SessionVector) TableName() string { return "session_vectors" }

// CancellationPolicy defines mentor-specific cancellation rules.
type CancellationPolicy struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID         string `gorm:"type:uuid;not null;uniqueIndex"`
	NoticeHours      int    `gorm:"not null;default:24"`
	RefundPercentage int    `gorm:"not null;default:100"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (CancellationPolicy) TableName() string { return "cancellation_policies" }

// QuickFeedback stores the post-session emoji micro-survey response.
type QuickFeedback struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string    `gorm:"type:uuid;not null;uniqueIndex:idx_qf_session_user"`
	UserID    string    `gorm:"type:uuid;not null;uniqueIndex:idx_qf_session_user"`
	Score     int       `gorm:"not null"` // 1=negative, 2=neutral, 3=positive
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (QuickFeedback) TableName() string { return "quick_feedbacks" }

// SessionTranscript stores a transcription job request and result for a session.
type SessionTranscript struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID      string `gorm:"type:uuid;not null;uniqueIndex"`
	Status         string `gorm:"size:32;not null;default:pending"` // 'pending', 'processing', 'completed', 'failed'
	TranscriptText string `gorm:"type:text"`
	RequestedBy    string `gorm:"type:uuid;not null"`
	CompletedAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (SessionTranscript) TableName() string { return "session_transcripts" }

// SessionAgenda represents a structured milestone roadmap for a mentorship session.
type SessionAgenda struct {
	ID        string              `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string              `gorm:"type:uuid;not null;uniqueIndex"`
	Title     string              `gorm:"size:255;not null"`
	CreatedAt time.Time           `gorm:"default:CURRENT_TIMESTAMP"`
	Items     []SessionAgendaItem `gorm:"foreignKey:AgendaID;constraint:OnDelete:CASCADE"`
}

func (SessionAgenda) TableName() string { return "session_agendas" }

// SessionAgendaItem represents an individual timed topic in a session agenda.
type SessionAgendaItem struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AgendaID     string    `gorm:"type:uuid;not null;index"`
	Title        string    `gorm:"size:255;not null"`
	DurationMins int       `gorm:"not null;default:10"`
	ItemOrder    int       `gorm:"not null;default:0"`
	IsCompleted  bool      `gorm:"not null;default:false"`
	Notes        string    `gorm:"type:text"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SessionAgendaItem) TableName() string { return "session_agenda_items" }

// SessionWorkspace represents an in-session collaborative whiteboard and code sandbox canvas.
type SessionWorkspace struct {
	ID              string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID       string    `gorm:"type:uuid;not null;uniqueIndex"`
	CodeLanguage    string    `gorm:"size:32;default:'golang'"`
	SourceCode      string    `gorm:"type:text"`
	ExecutionOutput string    `gorm:"type:text"`
	WhiteboardState string    `gorm:"type:text"` // JSON canvas objects / strokes
	LastEditedBy    string    `gorm:"type:uuid"`
	UpdatedAt       time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SessionWorkspace) TableName() string { return "session_workspaces" }

// GoalTask represents a deliverable task in a mentee's project goal kanban.
type GoalTask struct {
	ID             string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID      *string    `gorm:"type:uuid;index"`
	MenteeID       string     `gorm:"type:uuid;not null;index"`
	MentorID       string     `gorm:"type:uuid;not null;index"`
	Title          string     `gorm:"size:128;not null"`
	Description    string     `gorm:"type:text"`
	Status         string     `gorm:"size:32;not null;default:'todo';index"` // 'todo', 'in_progress', 'in_review', 'completed'
	Priority       string     `gorm:"size:16;default:'medium'"`
	DueDate        *time.Time `gorm:"index"`
	AttachmentURL  string     `gorm:"size:512"`
	MentorFeedback string     `gorm:"type:text"`
	CreatedAt      time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt      time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
}

func (GoalTask) TableName() string { return "goal_tasks" }

// AsyncTeardown represents an asynchronous video/code review request.
type AsyncTeardown struct {
	ID               string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID         string     `gorm:"type:uuid;not null;index"`
	MentorID         string     `gorm:"type:uuid;not null;index"`
	Title            string     `gorm:"size:128;not null"`
	Description      string     `gorm:"type:text;not null"`
	RepoOrAssetURL   string     `gorm:"size:512;not null"`
	VideoResponseURL string     `gorm:"size:512"`
	FeedbackText     string     `gorm:"type:text"`
	Status           string     `gorm:"size:32;not null;default:'requested';index"` // 'requested', 'in_progress', 'completed', 'rejected'
	PriceCents       int64      `gorm:"not null"`
	Rating           int        `gorm:"default:0"`
	CreatedAt        time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
	CompletedAt      *time.Time `gorm:"index"`
}

func (AsyncTeardown) TableName() string { return "async_teardowns" }

// CalendarSyncSettings stores OAuth 2-way sync credentials and calendar IDs.
type CalendarSyncSettings struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           string `gorm:"type:uuid;not null;uniqueIndex"`
	Provider         string `gorm:"size:32;not null;default:'google'"` // 'google', 'outlook'
	CalendarID       string `gorm:"size:255"`
	SyncEnabled      bool   `gorm:"default:true"`
	ImportBusyBlocks bool   `gorm:"default:true"`
	AutoCreateEvents bool   `gorm:"default:true"`
	LastSyncedAt     *time.Time
	SyncStatus       string    `gorm:"size:32;default:'active'"` // 'active', 'error', 'disconnected'
	CreatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CalendarSyncSettings) TableName() string { return "calendar_sync_settings" }

// SessionAttendance logs room attendance, join timestamps, and automated no-show resolution.
type SessionAttendance struct {
	ID                 string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID          string `gorm:"type:uuid;not null;uniqueIndex"`
	MentorJoinedAt     *time.Time
	MenteeJoinedAt     *time.Time
	GracePeriodMinutes int    `gorm:"default:15"`
	ResolutionStatus   string `gorm:"size:32;default:'pending';index"` // 'pending', 'both_present', 'mentor_no_show', 'mentee_no_show', 'excused'
	ActionApplied      string `gorm:"size:64;default:''"`              // 'refund_issued', 'mentor_compensated', 'credit_voucher_issued', 'rescheduled'
	ResolvedAt         *time.Time
	CreatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SessionAttendance) TableName() string { return "session_attendances" }
