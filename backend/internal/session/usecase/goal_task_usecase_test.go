package usecase_test

import (
	"context"
	"testing"

	"promentor/internal/session/domain"
	"promentor/internal/session/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockGoalTaskRepo struct {
	mock.Mock
}

func (m *MockGoalTaskRepo) CreateTask(ctx context.Context, task *domain.GoalTaskDTO) error {
	args := m.Called(ctx, task)
	if task != nil && task.ID == "" {
		task.ID = "task-123"
	}
	return args.Error(0)
}

func (m *MockGoalTaskRepo) GetTaskByID(ctx context.Context, id string) (*domain.GoalTaskDTO, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.GoalTaskDTO), args.Error(1)
}

func (m *MockGoalTaskRepo) ListTasks(ctx context.Context, userID, role, status string) ([]domain.GoalTaskDTO, error) {
	args := m.Called(ctx, userID, role, status)
	return args.Get(0).([]domain.GoalTaskDTO), args.Error(1)
}

func (m *MockGoalTaskRepo) UpdateStatus(ctx context.Context, id, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockGoalTaskRepo) ReviewTask(ctx context.Context, id, feedback, status string) error {
	args := m.Called(ctx, id, feedback, status)
	return args.Error(0)
}

func (m *MockGoalTaskRepo) DeleteTask(ctx context.Context, id, userID string) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

func TestGoalTaskUsecase(t *testing.T) {
	repo := new(MockGoalTaskRepo)
	uc := usecase.NewGoalTaskUsecase(repo)

	sessID := "sess-1"
	t.Run("create task", func(t *testing.T) {
		req := &domain.CreateGoalTaskRequest{
			SessionID:   &sessID,
			MentorID:    "mentor-1",
			Title:       "Deploy Redis cluster",
			Description: "Set up 3-node Redis Sentinel",
		}
		repo.On("CreateTask", mock.Anything, mock.Anything).Return(nil).Once()

		res, err := uc.CreateTask(context.Background(), "mentee-1", req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, "Deploy Redis cluster", res.Title)
		assert.Equal(t, "todo", res.Status)
	})

	t.Run("update task status", func(t *testing.T) {
		taskID := "task-1"
		repo.On("GetTaskByID", mock.Anything, taskID).Return(&domain.GoalTaskDTO{
			ID:       taskID,
			MenteeID: "mentee-1",
			MentorID: "mentor-1",
			Status:   "todo",
		}, nil).Once()

		repo.On("UpdateStatus", mock.Anything, taskID, "completed").Return(nil).Once()

		err := uc.UpdateStatus(context.Background(), "mentee-1", taskID, "completed")
		assert.NoError(t, err)
	})

	t.Run("review task by mentor", func(t *testing.T) {
		taskID := "task-1"
		repo.On("GetTaskByID", mock.Anything, taskID).Return(&domain.GoalTaskDTO{
			ID:       taskID,
			MenteeID: "mentee-1",
			MentorID: "mentor-1",
			Status:   "in_review",
		}, nil).Once()

		repo.On("ReviewTask", mock.Anything, taskID, "Great job on the configuration!", "completed").Return(nil).Once()

		req := &domain.ReviewGoalTaskRequest{
			MentorFeedback: "Great job on the configuration!",
			Status:         "completed",
		}
		err := uc.ReviewTask(context.Background(), "mentor-1", taskID, req)
		assert.NoError(t, err)
	})
}
