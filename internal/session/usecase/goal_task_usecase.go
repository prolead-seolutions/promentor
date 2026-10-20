package usecase

import (
	"context"
	"errors"
	"strings"

	"promentor/internal/session/domain"
)

type goalTaskUsecase struct {
	repo domain.GoalTaskRepository
}

func NewGoalTaskUsecase(repo domain.GoalTaskRepository) domain.GoalTaskUsecase {
	return &goalTaskUsecase{repo: repo}
}

func (u *goalTaskUsecase) CreateTask(ctx context.Context, creatorID string, req *domain.CreateGoalTaskRequest) (*domain.GoalTaskDTO, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("title is required")
	}

	menteeID := strings.TrimSpace(req.MenteeID)
	if menteeID == "" {
		menteeID = creatorID
	}
	mentorID := strings.TrimSpace(req.MentorID)
	if mentorID == "" {
		mentorID = creatorID
	}

	task := &domain.GoalTaskDTO{
		SessionID:     req.SessionID,
		MenteeID:      menteeID,
		MentorID:      mentorID,
		Title:         strings.TrimSpace(req.Title),
		Description:   strings.TrimSpace(req.Description),
		Status:        "todo",
		Priority:      req.Priority,
		DueDate:       req.DueDate,
		AttachmentURL: req.AttachmentURL,
	}

	if err := u.repo.CreateTask(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

func (u *goalTaskUsecase) ListTasks(ctx context.Context, userID, role, status string) ([]domain.GoalTaskDTO, error) {
	return u.repo.ListTasks(ctx, userID, role, status)
}

func (u *goalTaskUsecase) UpdateStatus(ctx context.Context, userID, taskID, status string) error {
	task, err := u.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return errors.New("task not found")
	}
	if task.MenteeID != userID && task.MentorID != userID {
		return errors.New("unauthorized to update this task")
	}

	validStatuses := map[string]bool{"todo": true, "in_progress": true, "in_review": true, "completed": true}
	if !validStatuses[status] {
		return errors.New("invalid status: must be todo, in_progress, in_review, or completed")
	}

	return u.repo.UpdateStatus(ctx, taskID, status)
}

func (u *goalTaskUsecase) ReviewTask(ctx context.Context, mentorID, taskID string, req *domain.ReviewGoalTaskRequest) error {
	task, err := u.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		return errors.New("task not found")
	}
	if task.MentorID != mentorID {
		return errors.New("only the assigned mentor can review this task")
	}

	status := req.Status
	if status == "" {
		status = "completed"
	}

	return u.repo.ReviewTask(ctx, taskID, req.MentorFeedback, status)
}

func (u *goalTaskUsecase) DeleteTask(ctx context.Context, userID, taskID string) error {
	return u.repo.DeleteTask(ctx, taskID, userID)
}
