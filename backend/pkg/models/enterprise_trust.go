package models

import "time"

// Message represents a chat message between two users.
type Message struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SenderID       string `gorm:"type:uuid;not null;index"`
	ReceiverID     string `gorm:"type:uuid;not null;index"`
	Content        string `gorm:"type:text;not null"`
	AttachmentURL  string `gorm:"size:512"`
	AttachmentType string `gorm:"size:64"`
	Read           bool   `gorm:"not null;default:false"`
	ReadAt         *time.Time
	CreatedAt      time.Time
}

func (Message) TableName() string { return "messages" }

// MessageReaction stores emoji reactions on messages.
type MessageReaction struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MessageID string    `gorm:"type:uuid;not null;index:idx_msg_user_emoji,unique"`
	UserID    string    `gorm:"type:uuid;not null;index:idx_msg_user_emoji,unique"`
	Emoji     string    `gorm:"size:32;not null;index:idx_msg_user_emoji,unique"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (MessageReaction) TableName() string { return "message_reactions" }

// Notification represents an in-app alert for a user.
type Notification struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string `gorm:"type:uuid;not null;index"`
	Type      string `gorm:"size:64;not null"`
	Title     string `gorm:"size:255;not null"`
	Message   string `gorm:"type:text;not null"`
	Data      string `gorm:"type:text"`
	IsRead    bool   `gorm:"not null;default:false"`
	CreatedAt time.Time
}

func (Notification) TableName() string { return "notifications" }

// PushSubscription stores Web Push API registration credentials for users.
type PushSubscription struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	Endpoint  string    `gorm:"type:text;not null;uniqueIndex"`
	P256dhKey string    `gorm:"size:255;not null"`
	AuthKey   string    `gorm:"size:255;not null"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (PushSubscription) TableName() string { return "push_subscriptions" }

// NotificationPreference stores granular multi-channel alert delivery preferences.
type NotificationPreference struct {
	ID                 string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID             string    `gorm:"type:uuid;not null;uniqueIndex"`
	EmailSessionAlert  bool      `gorm:"default:true"`
	EmailMarketing     bool      `gorm:"default:false"`
	PushSessionAlert   bool      `gorm:"default:true"`
	PushMessages       bool      `gorm:"default:true"`
	SMSSessionAlert    bool      `gorm:"default:false"`
	SlackWebhookURL    string    `gorm:"size:512;default:''"`
	QuietHoursEnabled  bool      `gorm:"default:false"`
	QuietHoursStartUTC string    `gorm:"size:8;default:'22:00'"`
	QuietHoursEndUTC   string    `gorm:"size:8;default:'08:00'"`
	CreatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (NotificationPreference) TableName() string { return "notification_preferences" }

// VerifiedCredential stores shareable digital certificates with verification hashes.
type VerifiedCredential struct {
	ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           string    `gorm:"type:uuid;not null;index"`
	Title            string    `gorm:"size:255;not null"`
	Category         string    `gorm:"size:64;not null"` // 'assessment', 'cohort', 'masterclass', 'skill_endorsement'
	IssuerName       string    `gorm:"size:128;default:'ProMentor Platform'"`
	VerificationHash string    `gorm:"size:128;not null;uniqueIndex"`
	ScorePercent     int       `gorm:"default:100"`
	SkillTags        string    `gorm:"size:255"` // comma separated
	MetadataJSON     string    `gorm:"type:text"`
	IssuedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	ExpiresAt        *time.Time
}

func (VerifiedCredential) TableName() string { return "verified_credentials" }

// EcosystemConnector stores webhook & third-party automation integration configs.
type EcosystemConnector struct {
	ID                string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID            string    `gorm:"type:uuid;not null;index"`
	Target            string    `gorm:"size:32;not null"` // 'slack', 'linear', 'notion', 'zapier'
	WebhookURL        string    `gorm:"size:512"`
	APITokenEncrypted string    `gorm:"type:text"`
	DatabaseOrChannel string    `gorm:"size:128"`
	SyncOnComplete    bool      `gorm:"default:true"`
	SyncOnActionItem  bool      `gorm:"default:true"`
	IsActive          bool      `gorm:"default:true"`
	CreatedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (EcosystemConnector) TableName() string { return "ecosystem_connectors" }

// Dispute records a formal dispute opened by a session participant.
type Dispute struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID   string `gorm:"type:uuid;not null;index"`
	OpenedBy    string `gorm:"type:uuid;not null;index"`
	Reason      string `gorm:"size:128;not null"`
	Evidence    string `gorm:"type:text"`
	Status      string `gorm:"size:32;not null;default:open"` // 'open', 'under_review', 'resolved_mentor', 'resolved_mentee', 'dismissed'
	AdminNote   string `gorm:"type:text"`
	ResolvedBy  string `gorm:"type:uuid"`
	ResolvedAt  *time.Time
	RefundCents int64 `gorm:"default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Dispute) TableName() string { return "disputes" }

// DisputeEvidence stores files, messages, and timeline evidence for a dispute.
type DisputeEvidence struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DisputeID   string    `gorm:"type:uuid;not null;index"`
	SubmittedBy string    `gorm:"type:uuid;not null;index"`
	FileType    string    `gorm:"size:64"`
	FileURL     string    `gorm:"size:512"`
	Notes       string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (DisputeEvidence) TableName() string { return "dispute_evidence" }

// IdentityVerification stores document upload and review status per user.
type IdentityVerification struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string `gorm:"type:uuid;not null;uniqueIndex"`
	DocumentURL string `gorm:"size:512;not null"`
	DocType     string `gorm:"size:64;not null"`                 // 'passport', 'drivers_license', 'national_id'
	Status      string `gorm:"size:32;not null;default:pending"` // 'pending', 'approved', 'rejected'
	ReviewNote  string `gorm:"type:text"`
	ReviewedBy  string `gorm:"type:uuid"`
	ReviewedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (IdentityVerification) TableName() string { return "identity_verifications" }

// RecordingConsent tracks explicit recording consent per session participant.
type RecordingConsent struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string    `gorm:"type:uuid;not null;index:idx_rec_consent,unique"`
	UserID    string    `gorm:"type:uuid;not null;index:idx_rec_consent,unique"`
	Consented bool      `gorm:"not null;default:false"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time
}

func (RecordingConsent) TableName() string { return "recording_consents" }

// Report represents a platform abuse report on any entity type.
type Report struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ReporterID string `gorm:"type:uuid;not null;index"`
	EntityType string `gorm:"size:64;not null"` // 'user', 'message', 'review', 'content'
	EntityID   string `gorm:"type:uuid;not null;index"`
	Reason     string `gorm:"size:128;not null"`
	Details    string `gorm:"type:text"`
	Status     string `gorm:"size:32;not null;default:pending"` // 'pending', 'resolved', 'dismissed'
	ResolvedBy string `gorm:"type:uuid"`
	ResolvedAt *time.Time
	CreatedAt  time.Time
}

func (Report) TableName() string { return "reports" }

// Organisation represents a B2B company account.
type Organisation struct {
	ID           string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OwnerID      string `gorm:"type:uuid;not null;index"`
	Name         string `gorm:"size:255;not null"`
	BillingEmail string `gorm:"size:255;not null"`
	SeatCount    int    `gorm:"not null;default:10"`
	Domain       string `gorm:"size:255;index"` // e.g. "acme.com" for SSO
	IsActive     bool   `gorm:"default:true"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Organisation) TableName() string { return "organisations" }

// OrgMember maps users to organisations with roles.
type OrgMember struct {
	ID             string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID          string    `gorm:"type:uuid;not null;index:idx_org_member,unique"`
	UserID         string    `gorm:"type:uuid;not null;index:idx_org_member,unique"`
	Role           string    `gorm:"size:32;not null;default:member"` // 'owner', 'admin', 'member'
	CreditAllotted int       `gorm:"default:0"`
	CreditUsed     int       `gorm:"default:0"`
	JoinedAt       time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (OrgMember) TableName() string { return "org_members" }

// CorporateStipend manages enterprise learning allowances for employees.
type CorporateStipend struct {
	ID                    string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganisationID        string    `gorm:"type:uuid;not null;index"`
	UserID                string    `gorm:"type:uuid;not null;uniqueIndex:idx_org_user_stipend"`
	MonthlyAllowanceCents int64     `gorm:"not null"`
	BalanceCents          int64     `gorm:"not null"`
	RefreshedAt           time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	CreatedAt             time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt             time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CorporateStipend) TableName() string { return "corporate_stipends" }

// LearningPath defines an ordered roadmap of series and session types for orgs.
type LearningPath struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID       string `gorm:"type:uuid;not null;index"`
	CreatedBy   string `gorm:"type:uuid;not null"`
	Title       string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`
	IsPublic    bool   `gorm:"default:false"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (LearningPath) TableName() string { return "learning_paths" }

// LearningPathStep is an individual item within a LearningPath.
type LearningPathStep struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	PathID     string `gorm:"type:uuid;not null;index"`
	StepType   string `gorm:"size:32;not null"`   // 'series', 'session', 'content'
	RefID      string `gorm:"type:uuid;not null"` // ID of the referenced entity
	Title      string `gorm:"size:255;not null"`
	OrderIndex int    `gorm:"not null;default:0"`
	CreatedAt  time.Time
}

func (LearningPathStep) TableName() string { return "learning_path_steps" }

// LearningPathEnrolment tracks a user's enrolment and progress in a path.
type LearningPathEnrolment struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	PathID         string `gorm:"type:uuid;not null;index:idx_path_enrol,unique"`
	UserID         string `gorm:"type:uuid;not null;index:idx_path_enrol,unique"`
	StepsCompleted int    `gorm:"default:0"`
	TotalSteps     int    `gorm:"default:0"`
	CompletedAt    *time.Time
	EnrolledAt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (LearningPathEnrolment) TableName() string { return "learning_path_enrolments" }

// CohortProgram defines multi-week guided structured career tracks, mentor classes, and certification programmes.
type CohortProgram struct {
	ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MentorID         *string   `gorm:"type:uuid;index" json:"mentor_id,omitempty"`
	MentorName       string    `gorm:"size:255;default:''" json:"mentor_name"`
	ProgramType      string    `gorm:"size:32;default:'cohort';index" json:"program_type"` // 'class', 'certification', 'cohort'
	Title            string    `gorm:"size:255;not null" json:"title"`
	Slug             string    `gorm:"size:128;uniqueIndex" json:"slug"`
	Description      string    `gorm:"type:text" json:"description"`
	RoleTrack        string    `gorm:"size:64;index" json:"role_track"` // e.g., 'Engineering Manager', 'AI Architect'
	DurationWeeks    int       `gorm:"default:8" json:"duration_weeks"`
	PriceCents       int64     `gorm:"default:0" json:"price_cents"`
	BillingInterval  string    `gorm:"size:32;default:'one_time'" json:"billing_interval"` // 'one_time', 'monthly'
	MaxParticipants  int       `gorm:"default:25" json:"max_participants"`
	StartDate        time.Time `gorm:"not null" json:"start_date"`
	EndDate          time.Time `gorm:"not null" json:"end_date"`
	Status           string    `gorm:"size:32;default:'published';index" json:"status"` // 'draft', 'published', 'in_progress', 'completed', 'archived'
	CurriculumJSON   string    `gorm:"type:text" json:"curriculum_json"`               // JSON array of modules & checkpoints
	CertificateTitle string    `gorm:"size:255;default:''" json:"certificate_title"`
	IsCertified      bool      `gorm:"default:false" json:"is_certified"`
	CreatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (CohortProgram) TableName() string { return "cohort_programs" }

// CohortEnrollment tracks mentee participation and progress in a cohort, class, or certification programme.
type CohortEnrollment struct {
	ID               string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CohortID         string     `gorm:"type:uuid;not null;index" json:"cohort_id"`
	UserID           string     `gorm:"type:uuid;not null;index" json:"user_id"`
	Status           string     `gorm:"size:32;default:'enrolled';index" json:"status"` // 'enrolled', 'completed', 'dropped'
	ProgressPercent  int        `gorm:"default:0" json:"progress_percent"`
	CompletedModules int        `gorm:"default:0" json:"completed_modules"`
	TotalModules     int        `gorm:"default:0" json:"total_modules"`
	EnrolledAt       time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"enrolled_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
}

func (CohortEnrollment) TableName() string { return "cohort_enrollments" }
