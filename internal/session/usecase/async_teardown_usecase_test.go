package usecase_test

import (
	"context"
	"testing"

	"promentor/internal/session/domain"
	"promentor/internal/session/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockAsyncTeardownRepo struct {
	mock.Mock
}

func (m *MockAsyncTeardownRepo) CreateTeardown(ctx context.Context, td *domain.AsyncTeardownDTO) error {
	args := m.Called(ctx, td)
	if td != nil && td.ID == "" {
		td.ID = "teardown-123"
	}
	return args.Error(0)
}

func (m *MockAsyncTeardownRepo) GetTeardownByID(ctx context.Context, id string) (*domain.AsyncTeardownDTO, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AsyncTeardownDTO), args.Error(1)
}

func (m *MockAsyncTeardownRepo) ListTeardowns(ctx context.Context, userID, role, status string) ([]domain.AsyncTeardownDTO, error) {
	args := m.Called(ctx, userID, role, status)
	return args.Get(0).([]domain.AsyncTeardownDTO), args.Error(1)
}

func (m *MockAsyncTeardownRepo) DeliverTeardown(ctx context.Context, id, videoURL, feedback string) error {
	args := m.Called(ctx, id, videoURL, feedback)
	return args.Error(0)
}

func (m *MockAsyncTeardownRepo) RateTeardown(ctx context.Context, id string, rating int) error {
	args := m.Called(ctx, id, rating)
	return args.Error(0)
}

func TestAsyncTeardownUsecase(t *testing.T) {
	repo := new(MockAsyncTeardownRepo)
	uc := usecase.NewAsyncTeardownUsecase(repo)

	t.Run("request teardown", func(t *testing.T) {
		req := &domain.RequestAsyncTeardownRequest{
			MentorID:       "mentor-1",
			Title:          "Golang Microservice Code Review",
			Description:    "Please review SQL queries and locking",
			RepoOrAssetURL: "https://github.com/user/repo",
			PriceCents:     5000,
		}
		repo.On("CreateTeardown", mock.Anything, mock.Anything).Return(nil).Once()

		res, err := uc.RequestTeardown(context.Background(), "mentee-1", req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, "requested", res.Status)
		assert.Equal(t, "Golang Microservice Code Review", res.Title)
	})

	t.Run("deliver teardown by assigned mentor", func(t *testing.T) {
		tdID := "teardown-1"
		repo.On("GetTeardownByID", mock.Anything, tdID).Return(&domain.AsyncTeardownDTO{
			ID:       tdID,
			MentorID: "mentor-1",
			Status:   "in_progress",
		}, nil).Once()

		repo.On("DeliverTeardown", mock.Anything, tdID, "https://loom.com/share/abc", "Refactored queries").Return(nil).Once()

		req := &domain.DeliverAsyncTeardownRequest{
			VideoResponseURL: "https://loom.com/share/abc",
			FeedbackText:     "Refactored queries",
		}

		err := uc.DeliverTeardown(context.Background(), "mentor-1", tdID, req)
		assert.NoError(t, err)
	})

	t.Run("rate teardown", func(t *testing.T) {
		tdID := "teardown-1"
		repo.On("GetTeardownByID", mock.Anything, tdID).Return(&domain.AsyncTeardownDTO{
			ID:       tdID,
			MenteeID: "mentee-1",
			Status:   "completed",
		}, nil).Once()

		repo.On("RateTeardown", mock.Anything, tdID, 5).Return(nil).Once()

		req := &domain.RateAsyncTeardownRequest{
			Rating: 5,
		}

		err := uc.RateTeardown(context.Background(), "mentee-1", tdID, req)
		assert.NoError(t, err)
	})
}
