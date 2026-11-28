package repository

import (
	"context"
	"time"

	"promentor/internal/communication/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type postgresCommunicationRepository struct {
	db *gorm.DB
}

func NewPostgresCommunicationRepository(db *gorm.DB) domain.CommunicationRepository {
	return &postgresCommunicationRepository{db: db}
}

func (r *postgresCommunicationRepository) SaveMessage(ctx context.Context, msg *domain.Message) error {
	m := &models.Message{
		SenderID:       msg.SenderID,
		ReceiverID:     msg.ReceiverID,
		Content:        msg.Content,
		AttachmentURL:  msg.AttachmentURL,
		AttachmentType: msg.AttachmentType,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	msg.ID = m.ID
	msg.Read = m.Read
	msg.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresCommunicationRepository) GetMessages(ctx context.Context, userID1, userID2 string, limit, offset int) ([]domain.Message, error) {
	// Fix #8: fetch messages and reactions in a single LEFT JOIN query instead of 2 round-trips.
	type msgRow struct {
		ID             string
		SenderID       string
		ReceiverID     string
		Content        string
		AttachmentURL  string
		AttachmentType string
		Read           bool
		ReadAt         *time.Time
		CreatedAt      time.Time
		// Reaction columns (NULL if no reaction for this row)
		ReactionID        *string
		ReactionUserID    *string
		ReactionEmoji     *string
		ReactionCreatedAt *time.Time
	}

	var rows []msgRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			m.id, m.sender_id, m.receiver_id, m.content,
			m.attachment_url, m.attachment_type, m.read, m.read_at, m.created_at,
			mr.id    AS reaction_id,
			mr.user_id AS reaction_user_id,
			mr.emoji AS reaction_emoji,
			mr.created_at AS reaction_created_at
		FROM (
			SELECT * FROM messages
			WHERE (sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)
			ORDER BY created_at DESC
			LIMIT ? OFFSET ?
		) m
		LEFT JOIN message_reactions mr ON mr.message_id = m.id
		ORDER BY m.created_at DESC
	`, userID1, userID2, userID2, userID1, limit, offset).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	// Re-group flat rows into messages with nested reactions.
	msgMap := make(map[string]*domain.Message)
	msgOrder := make([]string, 0)
	for _, r := range rows {
		if _, seen := msgMap[r.ID]; !seen {
			msg := &domain.Message{
				ID:             r.ID,
				SenderID:       r.SenderID,
				ReceiverID:     r.ReceiverID,
				Content:        r.Content,
				AttachmentURL:  r.AttachmentURL,
				AttachmentType: r.AttachmentType,
				Read:           r.Read,
				ReadAt:         r.ReadAt,
				CreatedAt:      r.CreatedAt,
			}
			msgMap[r.ID] = msg
			msgOrder = append(msgOrder, r.ID)
		}
		if r.ReactionID != nil {
			msgMap[r.ID].Reactions = append(msgMap[r.ID].Reactions, domain.MessageReaction{
				ID:        *r.ReactionID,
				MessageID: r.ID,
				UserID:    *r.ReactionUserID,
				Emoji:     *r.ReactionEmoji,
				CreatedAt: *r.ReactionCreatedAt,
			})
		}
	}

	messages := make([]domain.Message, 0, len(msgOrder))
	for _, id := range msgOrder {
		messages = append(messages, *msgMap[id])
	}
	return messages, nil
}


func (r *postgresCommunicationRepository) SearchMessages(ctx context.Context, userID1, userID2, query string) ([]domain.Message, error) {
	var rows []models.Message
	pattern := "%" + query + "%"

	err := r.db.WithContext(ctx).
		Where(
			r.db.Where("sender_id = ? AND receiver_id = ?", userID1, userID2).
				Or("sender_id = ? AND receiver_id = ?", userID2, userID1),
		).
		Where("content ILIKE ?", pattern).
		Order("created_at DESC").
		Limit(50).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	messages := make([]domain.Message, len(rows))
	for i, m := range rows {
		messages[i] = domain.Message{
			ID:             m.ID,
			SenderID:       m.SenderID,
			ReceiverID:     m.ReceiverID,
			Content:        m.Content,
			AttachmentURL:  m.AttachmentURL,
			AttachmentType: m.AttachmentType,
			Read:           m.Read,
			ReadAt:         m.ReadAt,
			CreatedAt:      m.CreatedAt,
		}
	}
	return messages, nil
}

func (r *postgresCommunicationRepository) MarkAsRead(ctx context.Context, receiverID, senderID string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&models.Message{}).
		Where("receiver_id = ? AND sender_id = ? AND read = ?", receiverID, senderID, false).
		Updates(map[string]interface{}{
			"read":    true,
			"read_at": now,
		}).Error
}

func (r *postgresCommunicationRepository) AddReaction(ctx context.Context, reaction *domain.MessageReaction) error {
	m := &models.MessageReaction{
		MessageID: reaction.MessageID,
		UserID:    reaction.UserID,
		Emoji:     reaction.Emoji,
		CreatedAt: time.Now().UTC(),
	}
	err := r.db.WithContext(ctx).
		Where(models.MessageReaction{MessageID: reaction.MessageID, UserID: reaction.UserID, Emoji: reaction.Emoji}).
		FirstOrCreate(m).Error
	if err != nil {
		return err
	}
	reaction.ID = m.ID
	reaction.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresCommunicationRepository) RemoveReaction(ctx context.Context, messageID, userID, emoji string) error {
	return r.db.WithContext(ctx).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		Delete(&models.MessageReaction{}).Error
}

func (r *postgresCommunicationRepository) GetReactionsForMessages(ctx context.Context, messageIDs []string) (map[string][]domain.MessageReaction, error) {
	result := make(map[string][]domain.MessageReaction)
	if len(messageIDs) == 0 {
		return result, nil
	}
	var rows []models.MessageReaction
	if err := r.db.WithContext(ctx).Where("message_id IN ?", messageIDs).Find(&rows).Error; err != nil {
		return result, err
	}
	for _, row := range rows {
		result[row.MessageID] = append(result[row.MessageID], domain.MessageReaction{
			ID:        row.ID,
			MessageID: row.MessageID,
			UserID:    row.UserID,
			Emoji:     row.Emoji,
			CreatedAt: row.CreatedAt,
		})
	}
	return result, nil
}
