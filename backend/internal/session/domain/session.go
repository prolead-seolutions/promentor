package domain

import (
	"context"
	"errors"
	"promentor/pkg/models"
	"time"
)

var (
	ErrSessionNotFound     = errors.New("session not found")
	ErrSessionForbidden    = errors.New("you are not a participant of this session")
	ErrInvalidStatus       = errors.New("invalid status transition")
	ErrDoubleBooking       = errors.New("the mentor is already booked for this date and time")
	ErrOutsideAvailability = errors.New("the requested session time is outside the mentor's scheduled availability")
	ErrQuotaExceeded       = errors.New("free tier limit reached: you can only book 1 session per calendar month. Upgrade to Premium for unlimited sessions")
	ErrSessionFull         = errors.New("group session has reached maximum participant capacity")
)

type Availability struct {
	ID        string    `json:"id"`
	MentorID  string    `json:"mentor_id"`
	DayOfWeek int       `json:"day_of_week"` // 0=Sunday to 6=Saturday
	StartTime string    `json:"start_time"`  // Format: "15:00:00"
	EndTime   string    `json:"end_time"`
	Timezone  string    `json:"timezone,omitempty"` // IANA zone the window is expressed in (the mentor's zone)
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Session struct {
	ID                 string     `json:"id"`
	MenteeID           string     `json:"mentee_id"`
	MentorID           string     `json:"mentor_id"`
	SessionDate        string     `json:"session_date"` // Format: "2023-11-25"
	StartTime          string     `json:"start_time"`
	EndTime            string     `json:"end_time"`
	Timezone           string     `json:"timezone"`
	Status             string     `json:"status"`                   // 'scheduled', 'completed', 'cancelled', 'rescheduled'
	BookingStatus      string     `json:"booking_status,omitempty"` // 'confirmed', 'pending_approval', 'rejected'
	IsInstantBook      bool       `json:"is_instant_book"`
	IsIntro            bool       `json:"is_intro"`
	IntroRateCents     int64      `json:"intro_rate_cents,omitempty"`
	MeetingLink        string     `json:"meeting_link,omitempty"`
	RecordingURL       string     `json:"recording_url,omitempty"`
	CancellationReason string     `json:"cancellation_reason,omitempty"`
	CancelledAt        *time.Time `json:"cancelled_at,omitempty"`
	RefundAmountCents  int64      `json:"refund_amount_cents,omitempty"`
	RescheduledFromID  string     `json:"rescheduled_from_id,omitempty"`
	RescheduleReason   string     `json:"reschedule_reason,omitempty"`
	Capacity           int        `json:"capacity"`
	ParticipantCount   int64      `json:"participant_count,omitempty"`
	BufferMinutes      int        `json:"buffer_minutes"`
	IsRecurring        bool       `json:"is_recurring"`
	RecurringGroupID   string     `json:"recurring_group_id,omitempty"`
	GoalStatus         string     `json:"goal_status,omitempty"`
	Topic              string     `json:"topic,omitempty"`
	Notes              string     `json:"notes,omitempty"`
	MentorName         string     `json:"mentor_name,omitempty"`
	MentorAvatar       string     `json:"mentor_avatar,omitempty"`
	MentorTitle        string     `json:"mentor_title,omitempty"`
	MenteeName         string     `json:"mentee_name,omitempty"`
	MenteeAvatar       string     `json:"mentee_avatar,omitempty"`
	MenteeTitle        string     `json:"mentee_title,omitempty"`
	MenteeCompany      string     `json:"mentee_company,omitempty"`
	MenteeBio          string     `json:"mentee_bio,omitempty"`
	MenteeEmail        string     `json:"mentee_email,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type SessionParticipant struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	UserID    string    `json:"user_id"`
	Status    string    `json:"status"`
	JoinedAt  time.Time `json:"joined_at"`
}

type RecurringSession struct {
	ID          string    `json:"id"`
	MentorID    string    `json:"mentor_id"`
	MenteeID    string    `json:"mentee_id"`
	DayOfWeek   int       `json:"day_of_week"`
	StartTime   string    `json:"start_time"`
	EndTime     string    `json:"end_time"`
	TotalWeeks  int       `json:"total_weeks"`
	CurrentWeek int       `json:"current_week"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type SessionGoal struct {
	ID          string    `json:"id"`
	SessionID   string    `json:"session_id"`
	GoalText    string    `json:"goal_text"`
	MenteeScore int       `json:"mentee_score"`
	MentorScore int       `json:"mentor_score"`
	CreatedAt   time.Time `json:"created_at"`
}

type SessionPrework struct {
	ID         string    `json:"id"`
	SessionID  string    `json:"session_id"`
	AgendaJSON string    `json:"agenda_json"`
	Notes      string    `json:"notes"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SessionNote struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type CancellationPolicy struct {
	ID               string    `json:"id"`
	MentorID         string    `json:"mentor_id"`
	NoticeHours      int       `json:"notice_hours"`
	RefundPercentage int       `json:"refund_percentage"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type AvailabilitySlot struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type SetAvailabilityRequest struct {
	DayOfWeek int                `json:"day_of_week"`
	StartTime string             `json:"start_time,omitempty"`
	EndTime   string             `json:"end_time,omitempty"`
	Active    *bool              `json:"active,omitempty"`
	Slots     []AvailabilitySlot `json:"slots,omitempty"`
}

type DayScheduleDTO struct {
	DayOfWeek int                `json:"day_of_week"`
	Active    bool               `json:"active"`
	Slots     []AvailabilitySlot `json:"slots"`
}

type AvailabilitySettingDTO struct {
	Timezone           string `json:"timezone"`
	MinNoticeHours     int    `json:"min_notice_hours"`
	BookingWindowWeeks int    `json:"booking_window_weeks"`
	MaxPerDay          int    `json:"max_per_day"`
	BufferMinutes      int    `json:"buffer_minutes"`
	IsAcceptingMentees bool   `json:"is_accepting_mentees"`
}

type AvailabilityOverrideDTO struct {
	ID            string    `json:"id"`
	MentorID      string    `json:"mentor_id"`
	Date          string    `json:"date"`
	IsUnavailable bool      `json:"is_unavailable"`
	StartTime     string    `json:"start_time,omitempty"`
	EndTime       string    `json:"end_time,omitempty"`
	Reason        string    `json:"reason,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type SetWeeklyAvailabilityRequest struct {
	Schedule           []DayScheduleDTO `json:"schedule"`
	Timezone           string           `json:"timezone,omitempty"`
	MinNoticeHours     int              `json:"min_notice_hours,omitempty"`
	BookingWindowWeeks int              `json:"booking_window_weeks,omitempty"`
	MaxPerDay          int              `json:"max_per_day,omitempty"`
	BufferMinutes      int              `json:"buffer_minutes,omitempty"`
	IsAcceptingMentees *bool            `json:"is_accepting_mentees,omitempty"`
}

type FullAvailabilityResponse struct {
	Slots     []Availability            `json:"slots"`
	Schedule  []DayScheduleDTO          `json:"schedule"`
	Settings  AvailabilitySettingDTO    `json:"settings"`
	Overrides []AvailabilityOverrideDTO `json:"overrides"`
}

type BookSessionRequest struct {
	MentorID      string `json:"mentor_id"`
	SessionDate   string `json:"session_date"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	Timezone      string `json:"timezone,omitempty"`
	Capacity      int    `json:"capacity,omitempty"`
	BufferMinutes int    `json:"buffer_minutes,omitempty"`
	Topic            string `json:"topic,omitempty"`
	Notes            string `json:"notes,omitempty"`
	UsePackageCredit bool   `json:"use_package_credit,omitempty"`
}

type BookRecurringRequest struct {
	MentorID   string `json:"mentor_id"`
	DayOfWeek  int    `json:"day_of_week"`
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
	TotalWeeks int    `json:"total_weeks"`
	StartDate  string `json:"start_date"`
	Timezone   string `json:"timezone,omitempty"`
}

type RescheduleSessionRequest struct {
	NewSessionDate string `json:"new_session_date"`
	NewStartTime   string `json:"new_start_time"`
	NewEndTime     string `json:"new_end_time"`
	Timezone       string `json:"timezone,omitempty"`
	Reason         string `json:"reason"`
}

type UpdateSessionStatusRequest struct {
	Status             string `json:"status"`              // 'completed' or 'cancelled'
	CancellationReason string `json:"cancellation_reason"` // optional, only for cancellations
}

type SavePreworkRequest struct {
	AgendaJSON string `json:"agenda_json"`
	Notes      string `json:"notes"`
	Status     string `json:"status"`
}

type SetGoalsRequest struct {
	Goals []string `json:"goals"`
}

type ScoreGoalRequest struct {
	Score int `json:"score"` // 1 to 5
}

type SaveNoteRequest struct {
	Content string `json:"content"`
}

type SetCancellationPolicyRequest struct {
	NoticeHours      int `json:"notice_hours"`
	RefundPercentage int `json:"refund_percentage"`
}

type ListOptions struct {
	Limit  int
	Offset int
}

func DefaultListOptions() ListOptions {
	return ListOptions{Limit: 20, Offset: 0}
}

type SessionRepository interface {
	SetAvailability(ctx context.Context, a *Availability) error
	SetDaySlots(ctx context.Context, mentorID string, dayOfWeek int, slots []AvailabilitySlot) error
	GetAvailability(ctx context.Context, mentorID string) ([]Availability, error)
	SetWeeklyAvailability(ctx context.Context, mentorID string, req *SetWeeklyAvailabilityRequest) error
	GetFullAvailability(ctx context.Context, mentorID string) (*FullAvailabilityResponse, error)
	GetAvailabilitySettings(ctx context.Context, mentorID string) (*AvailabilitySettingDTO, error)
	GetAvailabilityOverrides(ctx context.Context, mentorID string) ([]AvailabilityOverrideDTO, error)
	AddAvailabilityOverride(ctx context.Context, mentorID string, override *AvailabilityOverrideDTO) (*AvailabilityOverrideDTO, error)
	DeleteAvailabilityOverride(ctx context.Context, mentorID, overrideID string) error
	HasOverlap(ctx context.Context, mentorID, sessionDate, startTime, endTime, excludeSessionID string) (bool, error)
	IsWithinAvailability(ctx context.Context, mentorID string, dayOfWeek int, startTime, endTime string) (bool, error)
	GetMonthlySessionCount(ctx context.Context, menteeID string, year int, month time.Month) (int64, error)
	DeductPackageCredit(ctx context.Context, userID, mentorID string) error
	GetMentorTimezone(ctx context.Context, mentorID string) (string, error)
	BookSession(ctx context.Context, s *Session) error
	GetUserSessions(ctx context.Context, userID, role string, opts ListOptions) ([]Session, error)
	GetSessionByID(ctx context.Context, id string) (*Session, error)
	UpdateSessionStatus(ctx context.Context, id, status, reason string, cancelledAt *time.Time, refundCents int64) error
	UpdateSessionMeetingLink(ctx context.Context, id, meetingLink string) error
	RescheduleSession(ctx context.Context, oldSessionID string, newSession *Session) error

	// Participant / Group Session
	AddParticipant(ctx context.Context, p *SessionParticipant) error
	RemoveParticipant(ctx context.Context, sessionID, userID string) error
	GetParticipants(ctx context.Context, sessionID string) ([]SessionParticipant, error)
	GetParticipantCount(ctx context.Context, sessionID string) (int64, error)
	ListGroupSessions(ctx context.Context, mentorID string) ([]Session, error)

	// Recurring Sessions
	CreateRecurringSeries(ctx context.Context, rec *RecurringSession) error
	GetRecurringSeries(ctx context.Context, id string) (*RecurringSession, error)

	// Pre-work & Goals
	SavePrework(ctx context.Context, p *SessionPrework) error
	GetPrework(ctx context.Context, sessionID string) (*SessionPrework, error)
	CreateGoal(ctx context.Context, g *SessionGoal) error
	GetGoals(ctx context.Context, sessionID string) ([]SessionGoal, error)
	UpdateGoalScore(ctx context.Context, goalID string, isMentor bool, score int) error

	// Notes & Vectors
	SaveNote(ctx context.Context, note *SessionNote) error
	GetNotes(ctx context.Context, sessionID string) ([]SessionNote, error)
	SaveVector(ctx context.Context, sessionID, chunkText, embeddingVector string) error
	SearchVectors(ctx context.Context, sessionID string, queryVec []float64, topK int) ([]string, error)

	// Quick Feedback
	SaveQuickFeedback(ctx context.Context, sessionID, userID string, score int) error
	GetQuickFeedback(ctx context.Context, sessionID string) ([]models.QuickFeedback, error)

	// Cancellation Policy
	SetCancellationPolicy(ctx context.Context, policy *CancellationPolicy) error
	GetCancellationPolicy(ctx context.Context, mentorID string) (*CancellationPolicy, error)

	// Agenda & Collaborative Workspace
	SaveAgenda(ctx context.Context, sessionID, title string, items []CreateAgendaItemRequest) (*AgendaDTO, error)
	GetAgenda(ctx context.Context, sessionID string) (*AgendaDTO, error)
	CompleteAgendaItem(ctx context.Context, itemID string, completed bool) error
	SaveWorkspace(ctx context.Context, sessionID, editorID string, req *UpdateWorkspaceRequest) (*WorkspaceDTO, error)
	GetWorkspace(ctx context.Context, sessionID string) (*WorkspaceDTO, error)
}

type QuickFeedbackRequest struct {
	Score int `json:"score"` // 1=negative, 2=neutral, 3=positive
}

type CreateAgendaItemRequest struct {
	Title        string `json:"title"`
	DurationMins int    `json:"duration_mins"`
	Notes        string `json:"notes"`
}

type CreateAgendaRequest struct {
	Title string                    `json:"title"`
	Items []CreateAgendaItemRequest `json:"items"`
}

type AgendaItemDTO struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	DurationMins int    `json:"duration_mins"`
	ItemOrder    int    `json:"item_order"`
	IsCompleted  bool   `json:"is_completed"`
	Notes        string `json:"notes"`
}

type AgendaDTO struct {
	ID        string          `json:"id"`
	SessionID string          `json:"session_id"`
	Title     string          `json:"title"`
	Items     []AgendaItemDTO `json:"items"`
}

type UpdateWorkspaceRequest struct {
	CodeLanguage    string `json:"code_language"`
	SourceCode      string `json:"source_code"`
	ExecutionOutput string `json:"execution_output"`
	WhiteboardState string `json:"whiteboard_state"`
}

type WorkspaceDTO struct {
	SessionID       string    `json:"session_id"`
	CodeLanguage    string    `json:"code_language"`
	SourceCode      string    `json:"source_code"`
	ExecutionOutput string    `json:"execution_output"`
	WhiteboardState string    `json:"whiteboard_state"`
	LastEditedBy    string    `json:"last_edited_by"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CalendarInviteLinks struct {
	SessionID         string `json:"session_id"`
	Topic             string `json:"topic"`
	ICSURL            string `json:"ics_url"`
	GoogleCalendarURL string `json:"google_calendar_url"`
	OutlookWebURL     string `json:"outlook_web_url"`
	Office365URL      string `json:"office365_url"`
	YahooCalendarURL  string `json:"yahoo_calendar_url"`
}

type SessionChapter struct {
	TimestampSeconds   int    `json:"timestamp_seconds"`
	TimestampFormatted string `json:"timestamp_formatted"`
	Title              string `json:"title"`
	Summary            string `json:"summary"`
}

type SessionRecordingDTO struct {
	SessionID       string           `json:"session_id"`
	RoomCode        string           `json:"room_code"`
	RecordingURL    string           `json:"recording_url"`
	DurationSeconds int64            `json:"duration_seconds"`
	Status          string           `json:"status"` // "available", "processing", "unavailable"
	Chapters        []SessionChapter `json:"chapters"`
}

type SessionUsecase interface {
	SetAvailability(ctx context.Context, mentorID string, req *SetAvailabilityRequest) (*Availability, error)
	GetAvailability(ctx context.Context, mentorID string) ([]Availability, error)
	SetWeeklyAvailability(ctx context.Context, mentorID string, req *SetWeeklyAvailabilityRequest) (*FullAvailabilityResponse, error)
	GetFullAvailability(ctx context.Context, mentorID string) (*FullAvailabilityResponse, error)
	GetAvailabilityOverrides(ctx context.Context, mentorID string) ([]AvailabilityOverrideDTO, error)
	AddAvailabilityOverride(ctx context.Context, mentorID string, override *AvailabilityOverrideDTO) (*AvailabilityOverrideDTO, error)
	DeleteAvailabilityOverride(ctx context.Context, mentorID, overrideID string) error
	BookSession(ctx context.Context, menteeID, userTier string, req *BookSessionRequest) (*Session, error)
	BookRecurringSeries(ctx context.Context, menteeID, userTier string, req *BookRecurringRequest) (*RecurringSession, []Session, error)
	CreateGroupSession(ctx context.Context, mentorID string, req *CreateGroupSessionRequest) (*Session, error)
	ListGroupSessions(ctx context.Context, mentorID string) ([]Session, error)
	JoinGroupSession(ctx context.Context, sessionID, userID string) error
	LeaveGroupSession(ctx context.Context, sessionID, userID string) error
	GetSessionParticipants(ctx context.Context, sessionID string) ([]SessionParticipant, error)
	GetUserSessions(ctx context.Context, userID, role string, opts ListOptions) ([]Session, error)
	GetSessionByID(ctx context.Context, sessionID, userID, role string) (*Session, error)
	UpdateSessionStatus(ctx context.Context, sessionID, requesterID, role string, req *UpdateSessionStatusRequest) (*Session, error)
	RescheduleSession(ctx context.Context, sessionID, requesterID, role string, req *RescheduleSessionRequest) (*Session, error)
	GetCalendarICS(ctx context.Context, sessionID, requesterID, role string) (string, error)
	GetCalendarInviteLinks(ctx context.Context, sessionID, requesterID, role string) (*CalendarInviteLinks, error)
	GetSessionRecording(ctx context.Context, sessionID, requesterID, role string) (*SessionRecordingDTO, error)

	// Prework, Goals, Notes & Vector Insights
	SavePrework(ctx context.Context, sessionID, userID string, req *SavePreworkRequest) (*SessionPrework, error)
	GetPrework(ctx context.Context, sessionID, userID string) (*SessionPrework, error)
	SetGoals(ctx context.Context, sessionID, userID string, req *SetGoalsRequest) ([]SessionGoal, error)
	GetGoals(ctx context.Context, sessionID, userID string) ([]SessionGoal, error)
	ScoreGoal(ctx context.Context, sessionID, goalID, userID, role string, req *ScoreGoalRequest) error
	SaveNote(ctx context.Context, sessionID, userID string, req *SaveNoteRequest) (*SessionNote, error)
	GetNotes(ctx context.Context, sessionID, userID string) ([]SessionNote, error)
	GetSessionKeyMoments(ctx context.Context, sessionID, userID string) ([]string, error)
	SearchSessionNotes(ctx context.Context, sessionID, userID, query string) ([]string, error)

	// Quick Feedback
	SubmitQuickFeedback(ctx context.Context, sessionID, userID string, req *QuickFeedbackRequest) error
	GetQuickFeedback(ctx context.Context, sessionID, userID string) ([]models.QuickFeedback, error)

	// Cancellation Policy
	SetCancellationPolicy(ctx context.Context, mentorID string, req *SetCancellationPolicyRequest) (*CancellationPolicy, error)
	GetCancellationPolicy(ctx context.Context, mentorID string) (*CancellationPolicy, error)

	// In-Session Collaboration & Agendas
	SaveAgenda(ctx context.Context, sessionID, userID, role string, req *CreateAgendaRequest) (*AgendaDTO, error)
	GetAgenda(ctx context.Context, sessionID, userID, role string) (*AgendaDTO, error)
	CompleteAgendaItem(ctx context.Context, sessionID, itemID, userID, role string, completed bool) error
	SaveWorkspace(ctx context.Context, sessionID, userID, role string, req *UpdateWorkspaceRequest) (*WorkspaceDTO, error)
	GetWorkspace(ctx context.Context, sessionID, userID, role string) (*WorkspaceDTO, error)
}

type CreateGroupSessionRequest struct {
	SessionDate string `json:"session_date"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	Timezone    string `json:"timezone"`
	Capacity    int    `json:"capacity"`
	Topic       string `json:"topic"`
	Notes       string `json:"notes"`
}
