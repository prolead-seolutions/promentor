package repository

import (
	"context"
	"time"

	"promentor/internal/session/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type postgresGoalTaskRepository struct {
	db *gorm.DB
}

func NewPostgresGoalTaskRepository(db *gorm.DB) domain.GoalTaskRepository {
	return &postgresGoalTaskRepository{db: db}
}

func (r *postgresGoalTaskRepository) CreateTask(ctx context.Context, task *domain.GoalTaskDTO) error {
	m := models.GoalTask{
		SessionID:     task.SessionID,
		MenteeID:      task.MenteeID,
		MentorID:      task.MentorID,
		Title:         task.Title,
		Description:   task.Description,
		Status:        task.Status,
		Priority:      task.Priority,
		DueDate:       task.DueDate,
		AttachmentURL: task.AttachmentURL,
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	task.ID = m.ID
	task.CreatedAt = m.CreatedAt
	task.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresGoalTaskRepository) GetTaskByID(ctx context.Context, id string) (*domain.GoalTaskDTO, error) {
	var m models.GoalTask
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &domain.GoalTaskDTO{
		ID:             m.ID,
		SessionID:      m.SessionID,
		MenteeID:       m.MenteeID,
		MentorID:       m.MentorID,
		Title:          m.Title,
		Description:    m.Description,
		Status:         m.Status,
		Priority:       m.Priority,
		DueDate:        m.DueDate,
		AttachmentURL:  m.AttachmentURL,
		MentorFeedback: m.MentorFeedback,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}, nil
}

func (r *postgresGoalTaskRepository) ListTasks(ctx context.Context, userID, role, status string) ([]domain.GoalTaskDTO, error) {
	q := r.db.WithContext(ctx).Model(&models.GoalTask{})
	if role == "mentor" {
		q = q.Where("mentor_id = ? OR mentee_id = ?", userID, userID)
	} else {
		q = q.Where("mentee_id = ? OR mentor_id = ?", userID, userID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var rows []models.GoalTask
	if err := q.Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}

	res := make([]domain.GoalTaskDTO, len(rows))
	for i, m := range rows {
		res[i] = domain.GoalTaskDTO{
			ID:             m.ID,
			SessionID:      m.SessionID,
			MenteeID:       m.MenteeID,
			MentorID:       m.MentorID,
			Title:          m.Title,
			Description:    m.Description,
			Status:         m.Status,
			Priority:       m.Priority,
			DueDate:        m.DueDate,
			AttachmentURL:  m.AttachmentURL,
			MentorFeedback: m.MentorFeedback,
			CreatedAt:      m.CreatedAt,
			UpdatedAt:      m.UpdatedAt,
		}
	}
	return res, nil
}

func (r *postgresGoalTaskRepository) UpdateStatus(ctx context.Context, id, status string) error {
	return r.db.WithContext(ctx).Model(&models.GoalTask{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now().UTC(),
		}).Error
}

func (r *postgresGoalTaskRepository) ReviewTask(ctx context.Context, id, feedback, status string) error {
	updates := map[string]interface{}{
		"mentor_feedback": feedback,
		"updated_at":      time.Now().UTC(),
	}
	if status != "" {
		updates["status"] = status
	}
	return r.db.WithContext(ctx).Model(&models.GoalTask{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (r *postgresGoalTaskRepository) DeleteTask(ctx context.Context, id, userID string) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND (mentee_id = ? OR mentor_id = ?)", id, userID, userID).
		Delete(&models.GoalTask{}).Error
}
