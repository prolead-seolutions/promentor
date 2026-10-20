package usecase_test

import (
	"context"
	"testing"
	"time"

	"promentor/internal/content/domain"
	"promentor/internal/content/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockAssessmentRepo struct {
	mock.Mock
}

func (m *MockAssessmentRepo) CreateAssessment(ctx context.Context, a *domain.AssessmentDetailDTO, questions []domain.CreateAssessmentQuestionInput) error {
	args := m.Called(ctx, a, questions)
	if a != nil && a.ID == "" {
		a.ID = "assessment-123"
	}
	return args.Error(0)
}

func (m *MockAssessmentRepo) ListAssessments(ctx context.Context, category, difficulty string, limit, offset int) ([]domain.AssessmentDetailDTO, int64, error) {
	args := m.Called(ctx, category, difficulty, limit, offset)
	return args.Get(0).([]domain.AssessmentDetailDTO), args.Get(1).(int64), args.Error(2)
}

func (m *MockAssessmentRepo) GetAssessmentByID(ctx context.Context, id string, includeQuestions bool) (*domain.AssessmentDetailDTO, error) {
	args := m.Called(ctx, id, includeQuestions)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AssessmentDetailDTO), args.Error(1)
}

func (m *MockAssessmentRepo) GetQuestionsByAssessmentID(ctx context.Context, assessmentID string) ([]domain.AssessmentQuestionDTO, map[string]string, map[string]int, error) {
	args := m.Called(ctx, assessmentID)
	return args.Get(0).([]domain.AssessmentQuestionDTO), args.Get(1).(map[string]string), args.Get(2).(map[string]int), args.Error(3)
}

func (m *MockAssessmentRepo) SaveAttempt(ctx context.Context, attempt *domain.AssessmentResultDTO, answersJSON string, userID string) error {
	args := m.Called(ctx, attempt, answersJSON, userID)
	if attempt != nil && attempt.AttemptID == "" {
		attempt.AttemptID = "attempt-123"
	}
	return args.Error(0)
}

func (m *MockAssessmentRepo) ListUserAttempts(ctx context.Context, userID string) ([]domain.AssessmentAttemptHistoryItem, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.AssessmentAttemptHistoryItem), args.Error(1)
}

func TestAssessmentUsecase_CreateAssessment(t *testing.T) {
	repo := new(MockAssessmentRepo)
	uc := usecase.NewAssessmentUsecase(repo)

	t.Run("success", func(t *testing.T) {
		req := &domain.CreateAssessmentRequest{
			Title:               "Go Concurrency Assessment",
			Description:         "Test your knowledge of Go channels and goroutines",
			SkillCategory:       "backend",
			Difficulty:          "advanced",
			PassingScorePercent: 80,
			TimeLimitMinutes:    45,
			Questions: []domain.CreateAssessmentQuestionInput{
				{
					QuestionText:  "What is the zero value of a channel?",
					OptionA:       "nil",
					OptionB:       "open",
					OptionC:       "closed",
					OptionD:       "0",
					CorrectOption: "A",
					Explanation:   "Uninitialized channels are nil",
					Points:        10,
				},
			},
		}
		repo.On("CreateAssessment", mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()

		res, err := uc.CreateAssessment(context.Background(), "creator-1", req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, "Go Concurrency Assessment", res.Title)
		assert.Equal(t, 80, res.PassingScorePercent)
	})

	t.Run("missing title", func(t *testing.T) {
		req := &domain.CreateAssessmentRequest{
			Title: "",
		}
		_, err := uc.CreateAssessment(context.Background(), "creator-1", req)
		assert.Error(t, err)
	})
}

func TestAssessmentUsecase_SubmitAttempt(t *testing.T) {
	repo := new(MockAssessmentRepo)
	uc := usecase.NewAssessmentUsecase(repo)

	t.Run("passed attempt", func(t *testing.T) {
		assessmentID := "assessment-1"
		repo.On("GetAssessmentByID", mock.Anything, assessmentID, false).Return(&domain.AssessmentDetailDTO{
			ID:                  assessmentID,
			PassingScorePercent: 70,
		}, nil).Once()

		correctMap := map[string]string{"q1": "A", "q2": "B"}
		pointsMap := map[string]int{"q1": 10, "q2": 10}

		repo.On("GetQuestionsByAssessmentID", mock.Anything, assessmentID).Return([]domain.AssessmentQuestionDTO{}, correctMap, pointsMap, nil).Once()
		repo.On("SaveAttempt", mock.Anything, mock.Anything, mock.Anything, "user-1").Return(nil).Once()

		req := &domain.SubmitAssessmentRequest{
			Answers: map[string]string{
				"q1": "A", // correct
				"q2": "B", // correct
			},
		}

		res, err := uc.SubmitAttempt(context.Background(), "user-1", assessmentID, req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 100, res.ScorePercent)
		assert.True(t, res.IsPassed)
	})
}

func TestAssessmentUsecase_ListMyAttempts(t *testing.T) {
	repo := new(MockAssessmentRepo)
	uc := usecase.NewAssessmentUsecase(repo)

	now := time.Now().UTC()
	repo.On("ListUserAttempts", mock.Anything, "user-1").Return([]domain.AssessmentAttemptHistoryItem{
		{
			AttemptID:       "att-1",
			AssessmentID:    "assessment-1",
			AssessmentTitle: "Go Concurrency",
			SkillCategory:   "backend",
			ScorePercent:    100,
			IsPassed:        true,
			CompletedAt:     now,
		},
	}, nil).Once()

	attempts, err := uc.ListMyAttempts(context.Background(), "user-1")
	assert.NoError(t, err)
	assert.Len(t, attempts, 1)
	assert.Equal(t, "Go Concurrency", attempts[0].AssessmentTitle)
}
