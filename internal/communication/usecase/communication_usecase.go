package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"promentor/internal/communication/domain"
	sessionDomain "promentor/internal/session/domain"
	"promentor/pkg/config"
	"promentor/pkg/sanitize"
)

type communicationUsecase struct {
	repo        domain.CommunicationRepository
	sessionRepo sessionDomain.SessionRepository
}

func NewCommunicationUsecase(r domain.CommunicationRepository, sr sessionDomain.SessionRepository) domain.CommunicationUsecase {
	return &communicationUsecase{
		repo:        r,
		sessionRepo: sr,
	}
}

func (u *communicationUsecase) SendMessage(ctx context.Context, senderID string, req *domain.SendMessageRequest) (*domain.Message, error) {
	if req.ReceiverID == "" {
		return nil, errors.New("receiver_id is required")
	}
	if senderID == req.ReceiverID {
		return nil, errors.New("cannot send a direct message to yourself")
	}

	cleanContent := sanitize.HTML(req.Content)
	if strings.TrimSpace(cleanContent) == "" && strings.TrimSpace(req.AttachmentURL) == "" {
		return nil, errors.New("message content or attachment is required")
	}

	msg := &domain.Message{
		SenderID:       senderID,
		ReceiverID:     req.ReceiverID,
		Content:        cleanContent,
		AttachmentURL:  req.AttachmentURL,
		AttachmentType: req.AttachmentType,
	}

	if err := u.repo.SaveMessage(ctx, msg); err != nil {
		return nil, err
	}

	return msg, nil
}

func (u *communicationUsecase) GetConversation(ctx context.Context, currentUserID, peerID string, limit, offset int) ([]domain.Message, error) {
	return u.repo.GetMessages(ctx, currentUserID, peerID, limit, offset)
}

func (u *communicationUsecase) SearchConversation(ctx context.Context, currentUserID, peerID, query string) ([]domain.Message, error) {
	if query == "" {
		return u.repo.GetMessages(ctx, currentUserID, peerID, 50, 0)
	}
	return u.repo.SearchMessages(ctx, currentUserID, peerID, query)
}

func (u *communicationUsecase) MarkMessagesAsRead(ctx context.Context, currentUserID, peerID string) error {
	// currentUserID is the receiver, peerID is the sender
	return u.repo.MarkAsRead(ctx, currentUserID, peerID)
}

func (u *communicationUsecase) AddReaction(ctx context.Context, messageID, userID, emoji string) error {
	if emoji == "" {
		return errors.New("emoji cannot be empty")
	}
	r := &domain.MessageReaction{
		MessageID: messageID,
		UserID:    userID,
		Emoji:     emoji,
	}
	return u.repo.AddReaction(ctx, r)
}

func (u *communicationUsecase) RemoveReaction(ctx context.Context, messageID, userID, emoji string) error {
	return u.repo.RemoveReaction(ctx, messageID, userID, emoji)
}

func (u *communicationUsecase) GenerateVideoRoom(ctx context.Context, sessionID, userID string) (*domain.VideoRoomCredentials, error) {
	if u.sessionRepo != nil {
		session, err := u.sessionRepo.GetSessionByID(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		if session.MenteeID != userID && session.MentorID != userID {
			return nil, errors.New("you are not an authorized participant of this session")
		}
	}

	domainBase := config.Get("VIDEO_DOMAIN", "meet.promentor.internal")
	videoAppID := config.Get("VIDEO_APP_ID", "promentor")
	videoSecret := config.Get("VIDEO_APP_SECRET", config.Get("JWT_SECRET", "local-dev-video-secret"))

	now := time.Now().UTC()
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"aud":  "jitsi",
		"iss":  videoAppID,
		"sub":  domainBase,
		"room": sessionID,
		"iat":  now.Unix(),
		"exp":  now.Add(2 * time.Hour).Unix(),
		"context": map[string]interface{}{
			"user": map[string]interface{}{
				"id": userID,
			},
		},
	})
	signedToken, err := jwtToken.SignedString([]byte(videoSecret))
	if err != nil {
		return nil, fmt.Errorf("failed to sign video room token: %w", err)
	}

	roomURL := fmt.Sprintf("https://%s/%s?jwt=%s", domainBase, sessionID, signedToken)

	return &domain.VideoRoomCredentials{
		RoomID:   sessionID,
		RoomURL:  roomURL,
		Token:    signedToken,
		Provider: "webrtc_jitsi",
	}, nil
}
