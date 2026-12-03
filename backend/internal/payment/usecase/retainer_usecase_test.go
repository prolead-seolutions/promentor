package usecase_test

import (
	"context"
	"testing"

	"promentor/internal/payment/domain"
	"promentor/internal/payment/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRetainerRepo struct {
	mock.Mock
}

func (m *MockRetainerRepo) CreateRetainer(ctx context.Context, r *domain.RetainerDTO) error {
	args := m.Called(ctx, r)
	if r != nil && r.ID == "" {
		r.ID = "retainer-123"
	}
	return args.Error(0)
}

func (m *MockRetainerRepo) GetRetainerByID(ctx context.Context, id string) (*domain.RetainerDTO, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RetainerDTO), args.Error(1)
}

func (m *MockRetainerRepo) ListRetainers(ctx context.Context, userID, role string) ([]domain.RetainerDTO, error) {
	args := m.Called(ctx, userID, role)
	return args.Get(0).([]domain.RetainerDTO), args.Error(1)
}

func (m *MockRetainerRepo) CancelRetainer(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRetainerRepo) CreateCoMentorSplit(ctx context.Context, split *domain.CoMentorSplitDTO) error {
	args := m.Called(ctx, split)
	if split != nil && split.ID == "" {
		split.ID = "split-123"
	}
	return args.Error(0)
}

func (m *MockRetainerRepo) GetCoMentorSplitBySessionID(ctx context.Context, sessionID string) (*domain.CoMentorSplitDTO, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.CoMentorSplitDTO), args.Error(1)
}

func TestRetainerUsecase(t *testing.T) {
	repo := new(MockRetainerRepo)
	uc := usecase.NewRetainerUsecase(repo)

	t.Run("subscribe retainer", func(t *testing.T) {
		req := &domain.SubscribeRetainerRequest{
			MentorID:               "mentor-1",
			MonthlyFeeCents:        30000,
			WeeklyMinutesAllocated: 60,
			SLAResponseHours:       2,
		}
		repo.On("CreateRetainer", mock.Anything, mock.Anything).Return(nil).Once()

		res, err := uc.SubscribeRetainer(context.Background(), "mentee-1", req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, "active", res.Status)
		assert.Equal(t, int64(30000), res.MonthlyFeeCents)
		assert.Equal(t, 60, res.WeeklyMinutesAllocated)
	})

	t.Run("set co-mentor split", func(t *testing.T) {
		req := &domain.SetCoMentorSplitRequest{
			SessionID:        "session-1",
			CoMentorID:       "mentor-2",
			SplitPercentLead: 60,
			SplitPercentCo:   40,
		}
		repo.On("CreateCoMentorSplit", mock.Anything, mock.Anything).Return(nil).Once()

		res, err := uc.SetCoMentorSplit(context.Background(), "mentor-1", req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 60, res.SplitPercentLead)
		assert.Equal(t, 40, res.SplitPercentCo)
	})

	t.Run("invalid split percentage sum", func(t *testing.T) {
		req := &domain.SetCoMentorSplitRequest{
			SessionID:        "session-1",
			CoMentorID:       "mentor-2",
			SplitPercentLead: 50,
			SplitPercentCo:   30,
		}

		_, err := uc.SetCoMentorSplit(context.Background(), "mentor-1", req)
		assert.Error(t, err)
	})
}
