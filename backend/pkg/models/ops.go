package models

import "time"

// AuditLog captures high-risk actions and administrative operations with tamper-proof HMAC signatures.
type AuditLog struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ActorID       string `gorm:"type:uuid;not null;index"`
	Action        string `gorm:"size:128;not null"`
	TargetType    string `gorm:"size:64;not null"`
	TargetID      string `gorm:"type:uuid;not null"`
	Details       string `gorm:"type:text"`
	IPAddress     string `gorm:"size:64"`
	HMACSignature string `gorm:"size:128"`
	CreatedAt     time.Time
}

func (AuditLog) TableName() string { return "audit_logs" }

// Webhook stores a registered outbound webhook endpoint.
type Webhook struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string `gorm:"type:uuid;not null;index"`
	URL       string `gorm:"size:512;not null"`
	Secret    string `gorm:"size:255;not null"`  // HMAC-SHA256 signing secret (stored encrypted)
	Events    string `gorm:"type:text;not null"` // JSON array: ["session.completed","payment.released"]
	IsActive  bool   `gorm:"default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Webhook) TableName() string { return "webhooks" }

// WebhookDelivery logs each outbound webhook dispatch attempt.
type WebhookDelivery struct {
	ID          string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	WebhookID   string     `gorm:"type:uuid;not null;index"`
	EventType   string     `gorm:"size:64;not null"`
	Payload     string     `gorm:"type:text;not null"`
	StatusCode  int        `gorm:"default:0"`
	Attempts    int        `gorm:"default:0"`
	NextRetryAt *time.Time `gorm:"index"`
	Status      string     `gorm:"size:32;not null;default:pending"` // 'pending', 'success', 'failed'
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (WebhookDelivery) TableName() string { return "webhook_deliveries" }

// ProcessedWebhookEvent ensures idempotency for external webhook callbacks (e.g. Stripe).
type ProcessedWebhookEvent struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID   string    `gorm:"size:128;not null;uniqueIndex"`
	Source    string    `gorm:"size:64;not null;default:stripe"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (ProcessedWebhookEvent) TableName() string { return "processed_webhook_events" }

// OutboxEvent provides reliable event dispatching via the Transactional Outbox pattern.
type OutboxEvent struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventType   string    `gorm:"size:128;not null;index"`
	Payload     string    `gorm:"type:text;not null"`
	Status      string    `gorm:"size:32;not null;default:'pending';index"` // "pending", "processed", "failed", "dead_letter"
	RetryCount  int       `gorm:"not null;default:0"`
	NextRetryAt time.Time `gorm:"index"`
	ProcessedAt *time.Time
	LastError   string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP;index"`
}

func (OutboxEvent) TableName() string { return "outbox_events" }

// Experiment defines an A/B test variant split.
type Experiment struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name            string `gorm:"size:128;not null;uniqueIndex"`
	VariantAPercent int    `gorm:"not null;default:50"` // 0-100; remainder goes to variant B
	IsActive        bool   `gorm:"default:true"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (Experiment) TableName() string { return "experiments" }

// FunnelEvent records a single step in the booking conversion funnel.
type FunnelEvent struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;index"`
	SessionID string    `gorm:"type:uuid;index"`
	EventType string    `gorm:"size:64;not null;index"` // 'search', 'profile_view', 'slot_select', 'payment_start', 'confirm'
	Metadata  string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (FunnelEvent) TableName() string { return "funnel_events" }

// SystemSetting stores global dynamic configuration, feature flags, and maintenance banners.
type SystemSetting struct {
	Key         string    `gorm:"size:128;primaryKey"`
	Value       string    `gorm:"type:text;not null"`
	Description string    `gorm:"size:255"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SystemSetting) TableName() string { return "system_settings" }

// MarketingCampaign represents a scheduled announcement or re-engagement campaign.
type MarketingCampaign struct {
	ID             string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name           string     `gorm:"size:150;not null"`
	TargetAudience string     `gorm:"size:64;not null;default:'all'"` // "all", "mentors", "mentees", "inactive_14d"
	Subject        string     `gorm:"size:255;not null"`
	Body           string     `gorm:"type:text;not null"`
	Channel        string     `gorm:"size:32;not null;default:'both'"`  // "in_app", "email", "both"
	Status         string     `gorm:"size:32;not null;default:'draft'"` // "draft", "scheduled", "sent", "cancelled"
	ScheduledAt    *time.Time `gorm:"index"`
	SentAt         *time.Time
	SentCount      int       `gorm:"default:0"`
	CreatedBy      string    `gorm:"type:uuid;not null"`
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (MarketingCampaign) TableName() string { return "marketing_campaigns" }

// FraudAlert tracks high-risk transaction anomalies and velocity spikes.
type FraudAlert struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	RiskScore int       `gorm:"not null"` // 0-100 score
	Reason    string    `gorm:"size:255;not null"`
	Status    string    `gorm:"size:32;not null;default:'open'"` // "open", "dismissed", "actioned"
	Metadata  string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;index"`
}

func (FraudAlert) TableName() string { return "fraud_alerts" }

// SystemBackupRecord logs database metadata snapshots and archival backups.
type SystemBackupRecord struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SnapshotType string    `gorm:"size:64;not null;default:'metadata'"`
	SizeMB       float64   `gorm:"type:decimal(10,2);not null"`
	Status       string    `gorm:"size:32;not null;default:'completed'"`
	Location     string    `gorm:"size:512"`
	CreatedBy    string    `gorm:"type:uuid;not null"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SystemBackupRecord) TableName() string { return "system_backup_records" }
