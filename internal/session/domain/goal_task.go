package domain

import (
	"context"
	"time"
)

type CreateGoalTaskRequest struct {
	SessionID     *string    `json:"session_id,omitempty"`
	MenteeID      string     `json:"mentee_id,omitempty"`
	MentorID      string     `json:"mentor_id,omitempty"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Priority      string     `json:"priority,omitempty"`
	DueDate       *time.Time `json:"due_date,omitempty"`
	AttachmentURL string     `json:"attachment_url,omitempty"`
}

type UpdateGoalTaskStatusRequest struct {
	Status string `json:"status"` // "todo", "in_progress", "in_review", "completed"
}

type ReviewGoalTaskRequest struct {
	MentorFeedback string `json:"mentor_feedback"`
	Status         string `json:"status,omitempty"` // "completed" or "in_progress"
}

type GoalTaskDTO struct {
	ID             string     `json:"id"`
	SessionID      *string    `json:"session_id,omitempty"`
	MenteeID       string     `json:"mentee_id"`
	MentorID       string     `json:"mentor_id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Status         string     `json:"status"`
	Priority       string     `json:"priority,omitempty"`
	DueDate        *time.Time `json:"due_date,omitempty"`
	AttachmentURL  string     `json:"attachment_url,omitempty"`
	MentorFeedback string     `json:"mentor_feedback,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type GoalTaskRepository interface {
	CreateTask(ctx context.Context, task *GoalTaskDTO) error
	GetTaskByID(ctx context.Context, id string) (*GoalTaskDTO, error)
	ListTasks(ctx context.Context, userID, role, status string) ([]GoalTaskDTO, error)
	UpdateStatus(ctx context.Context, id, status string) error
	ReviewTask(ctx context.Context, id, feedback, status string) error
	DeleteTask(ctx context.Context, id, userID string) error
}

type GoalTaskUsecase interface {
	CreateTask(ctx context.Context, menteeID string, req *CreateGoalTaskRequest) (*GoalTaskDTO, error)
	ListTasks(ctx context.Context, userID, role, status string) ([]GoalTaskDTO, error)
	UpdateStatus(ctx context.Context, userID, taskID, status string) error
	ReviewTask(ctx context.Context, mentorID, taskID string, req *ReviewGoalTaskRequest) error
	DeleteTask(ctx context.Context, userID, taskID string) error
}
