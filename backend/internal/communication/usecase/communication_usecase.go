package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"promentor/internal/communication/domain"
	sessionDomain "promentor/internal/session/domain"
	"promentor/pkg/proleadmeet"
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
	var session *sessionDomain.Session
	if u.sessionRepo != nil {
		var err error
		session, err = u.sessionRepo.GetSessionByID(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		if session.MenteeID != userID && session.MentorID != userID {
			return nil, errors.New("you are not an authorized participant of this session")
		}
	}

	role := "speaker"
	participantName := "Mentee"
	topic := "Strategy Mentorship Session"

	if session != nil {
		if session.Topic != "" {
			topic = session.Topic
		}
		if userID == session.MentorID {
			role = "host"
			if session.MentorName != "" {
				participantName = session.MentorName
			} else {
				participantName = "Mentor"
			}
		} else {
			role = "speaker"
			if session.MenteeName != "" {
				participantName = session.MenteeName
			} else {
				participantName = "Mentee"
			}
		}
	}

	client := proleadmeet.DefaultClient()
	var roomCode string
	if session != nil && session.MeetingLink != "" {
		if idx := strings.Index(session.MeetingLink, "/room/"); idx != -1 {
			sub := session.MeetingLink[idx+len("/room/"):]
			if qIdx := strings.Index(sub, "?"); qIdx != -1 {
				sub = sub[:qIdx]
			}
			if sub != "" {
				roomCode = sub
			}
		}
	}
	if roomCode == "" {
		rnd := make([]byte, 12)
		_, _ = rand.Read(rnd)
		roomCode = "pm-rm-" + hex.EncodeToString(rnd)
	}

	// Create or ensure room exists on ProLead Meet via API
	room, err := client.CreateRoom(ctx, topic, roomCode)
	if err == nil && room != nil && room.Code != "" {
		roomCode = room.Code
	}

	// Mint scoped participant token via ProLead Meet API
	tokenResp, err := client.GenerateParticipantToken(ctx, roomCode, participantName, role, 4)
	tokenStr := ""
	if err == nil && tokenResp != nil {
		tokenStr = tokenResp.Token
	}

	roomURL := client.BuildRoomURL(roomCode, tokenStr, participantName)

	if session != nil && u.sessionRepo != nil && (session.MeetingLink == "" || strings.Contains(session.MeetingLink, "localhost:4201")) {
		cleanBaseLink := client.BuildRoomURL(roomCode, "", "")
		_ = u.sessionRepo.UpdateSessionMeetingLink(ctx, sessionID, cleanBaseLink)
	}

	return &domain.VideoRoomCredentials{
		RoomID:   sessionID,
		RoomCode: roomCode,
		RoomURL:  roomURL,
		Token:    tokenStr,
		Provider: "prolead_meet",
	}, nil
}

func (u *communicationUsecase) GetVideoCallMetrics(ctx context.Context, sessionID, userID string) (*domain.VideoCallMetrics, error) {
	var session *sessionDomain.Session
	if u.sessionRepo != nil {
		var err error
		session, err = u.sessionRepo.GetSessionByID(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		if session.MenteeID != userID && session.MentorID != userID {
			return nil, errors.New("you are not an authorized participant of this session")
		}
	}

	roomCode := fmt.Sprintf("pro-sess-%s", sessionID)
	if session != nil && session.MeetingLink != "" {
		if idx := strings.Index(session.MeetingLink, "/room/"); idx != -1 {
			sub := session.MeetingLink[idx+len("/room/"):]
			if qIdx := strings.Index(sub, "?"); qIdx != -1 {
				sub = sub[:qIdx]
			}
			if sub != "" {
				roomCode = sub
			}
		} else if idx := strings.Index(session.MeetingLink, "/meet/"); idx != -1 {
			sub := session.MeetingLink[idx+len("/meet/"):]
			if qIdx := strings.Index(sub, "?"); qIdx != -1 {
				sub = sub[:qIdx]
			}
			if sub != "" {
				roomCode = sub
			}
		}
	}

	if len(roomCode) > 30 && strings.HasPrefix(roomCode, "pro-sess-") {
		roomCode = roomCode[:30]
	}

	client := proleadmeet.DefaultClient()
	res, err := client.GetRoomMetrics(ctx, roomCode)
	if err != nil || res == nil {
		return &domain.VideoCallMetrics{
			SessionID:              sessionID,
			RoomCode:               roomCode,
			IsActive:               false,
			DurationSeconds:        0,
			DurationMinutes:        0,
			DurationFormatted:      "0s",
			ActiveParticipantCount: 0,
			TotalParticipantsSeen:  0,
			Participants:           []domain.VideoCallParticipantMetric{},
		}, nil
	}

	var participants []domain.VideoCallParticipantMetric
	for _, p := range res.Participants {
		participants = append(participants, domain.VideoCallParticipantMetric{
			PeerID:            p.PeerID,
			DisplayName:       p.DisplayName,
			Role:              p.Role,
			JoinedAt:          p.JoinedAt,
			LeftAt:            p.LeftAt,
			DurationSeconds:   p.DurationSeconds,
			DurationFormatted: p.DurationFormatted,
			IsOnline:          p.IsOnline,
		})
	}

	durationMins := (res.DurationSeconds + 59) / 60
	if res.DurationSeconds == 0 {
		durationMins = 0
	}

	return &domain.VideoCallMetrics{
		SessionID:              sessionID,
		RoomCode:               res.RoomCode,
		IsActive:               res.IsActive,
		DurationSeconds:        res.DurationSeconds,
		DurationMinutes:        durationMins,
		DurationFormatted:      res.DurationFormatted,
		StartedAt:              res.StartedAt,
		EndedAt:                res.EndedAt,
		ActiveParticipantCount: res.ActiveParticipantCount,
		TotalParticipantsSeen:  res.TotalParticipantsSeen,
		MOSScore:               res.MOSScore,
		QualityRating:          res.QualityRating,
		Participants:           participants,
	}, nil
}
