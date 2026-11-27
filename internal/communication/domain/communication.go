package domain

import (
	"context"
	"time"
)

type Message struct {
	ID             string            `json:"id"`
	SenderID       string            `json:"sender_id"`
	ReceiverID     string            `json:"receiver_id"`
	Content        string            `json:"content"`
	AttachmentURL  string            `json:"attachment_url,omitempty"`
	AttachmentType string            `json:"attachment_type,omitempty"`
	Read           bool              `json:"read"`
	ReadAt         *time.Time        `json:"read_at,omitempty"`
	Reactions      []MessageReaction `json:"reactions,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
}

type MessageReaction struct {
	ID        string    `json:"id"`
	MessageID string    `json:"message_id"`
	UserID    string    `json:"user_id"`
	Emoji     string    `json:"emoji"`
	CreatedAt time.Time `json:"created_at"`
}

type SendMessageRequest struct {
	ReceiverID     string `json:"receiver_id"`
	Content        string `json:"content"`
	AttachmentURL  string `json:"attachment_url,omitempty"`
	AttachmentType string `json:"attachment_type,omitempty"` // 'image', 'document', 'audio'
}

type ReactMessageRequest struct {
	Emoji string `json:"emoji"`
}

type VideoRoomCredentials struct {
	RoomID       string `json:"room_id"`
	RoomCode     string `json:"room_code,omitempty"`
	RoomURL      string `json:"room_url"`
	Token        string `json:"token"`
	Provider     string `json:"provider"`
	RecordingURL string `json:"recording_url,omitempty"`
}

type VideoCallParticipantMetric struct {
	PeerID            string     `json:"peer_id"`
	DisplayName       string     `json:"display_name"`
	Role              string     `json:"role"`
	JoinedAt          time.Time  `json:"joined_at"`
	LeftAt            *time.Time `json:"left_at,omitempty"`
	DurationSeconds   int64      `json:"duration_seconds"`
	DurationFormatted string     `json:"duration_formatted"`
	IsOnline          bool       `json:"is_online"`
}

type VideoCallMetrics struct {
	SessionID              string                       `json:"session_id"`
	RoomCode               string                       `json:"room_code"`
	IsActive               bool                         `json:"is_active"`
	DurationSeconds        int64                        `json:"duration_seconds"`
	DurationMinutes        int64                        `json:"duration_minutes"`
	DurationFormatted      string                       `json:"duration_formatted"`
	StartedAt              *time.Time                   `json:"started_at,omitempty"`
	EndedAt                *time.Time                   `json:"ended_at,omitempty"`
	ActiveParticipantCount int                          `json:"active_participant_count"`
	TotalParticipantsSeen  int                          `json:"total_participants_seen"`
	MOSScore               float64                      `json:"mos_score,omitempty"`
	QualityRating          string                       `json:"quality_rating,omitempty"`
	Participants           []VideoCallParticipantMetric `json:"participants"`
}

type CommunicationRepository interface {
	SaveMessage(ctx context.Context, msg *Message) error
	GetMessages(ctx context.Context, userID1, userID2 string, limit, offset int) ([]Message, error)
	SearchMessages(ctx context.Context, userID1, userID2, query string) ([]Message, error)
	MarkAsRead(ctx context.Context, receiverID, senderID string) error
	AddReaction(ctx context.Context, r *MessageReaction) error
	RemoveReaction(ctx context.Context, messageID, userID, emoji string) error
	GetReactionsForMessages(ctx context.Context, messageIDs []string) (map[string][]MessageReaction, error)
}

type CommunicationUsecase interface {
	SendMessage(ctx context.Context, senderID string, req *SendMessageRequest) (*Message, error)
	GetConversation(ctx context.Context, currentUserID, peerID string, limit, offset int) ([]Message, error)
	SearchConversation(ctx context.Context, currentUserID, peerID, query string) ([]Message, error)
	MarkMessagesAsRead(ctx context.Context, currentUserID, peerID string) error
	AddReaction(ctx context.Context, messageID, userID, emoji string) error
	RemoveReaction(ctx context.Context, messageID, userID, emoji string) error
	GenerateVideoRoom(ctx context.Context, sessionID, userID string) (*VideoRoomCredentials, error)
	GetVideoCallMetrics(ctx context.Context, sessionID, userID string) (*VideoCallMetrics, error)
}
