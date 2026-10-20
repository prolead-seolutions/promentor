package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"promentor/internal/content/domain"
	"promentor/pkg/logger"

	"go.uber.org/zap"
)

type assessmentUsecase struct {
	repo domain.AssessmentRepository
}

func NewAssessmentUsecase(repo domain.AssessmentRepository) domain.AssessmentUsecase {
	return &assessmentUsecase{repo: repo}
}

func (u *assessmentUsecase) CreateAssessment(ctx context.Context, creatorID string, req *domain.CreateAssessmentRequest) (*domain.AssessmentDetailDTO, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("title is required")
	}
	if strings.TrimSpace(req.SkillCategory) == "" {
		return nil, errors.New("skill_category is required")
	}
	if len(req.Questions) == 0 {
		return nil, errors.New("at least one question is required for assessment")
	}

	passPercent := req.PassingScorePercent
	if passPercent <= 0 || passPercent > 100 {
		passPercent = 70
	}
	timeLimit := req.TimeLimitMinutes
	if timeLimit <= 0 {
		timeLimit = 30
	}

	difficulty := strings.ToLower(req.Difficulty)
	if difficulty != "beginner" && difficulty != "intermediate" && difficulty != "advanced" {
		difficulty = "intermediate"
	}

	dto := &domain.AssessmentDetailDTO{
		CreatorID:           creatorID,
		Title:               strings.TrimSpace(req.Title),
		Description:         strings.TrimSpace(req.Description),
		SkillCategory:       strings.TrimSpace(req.SkillCategory),
		Difficulty:          difficulty,
		TimeLimitMinutes:    timeLimit,
		PassingScorePercent: passPercent,
		QuestionsCount:      len(req.Questions),
	}

	if err := u.repo.CreateAssessment(ctx, dto, req.Questions); err != nil {
		return nil, err
	}
	return dto, nil
}

func (u *assessmentUsecase) ListAssessments(ctx context.Context, category, difficulty string, limit, offset int) ([]domain.AssessmentDetailDTO, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	return u.repo.ListAssessments(ctx, category, difficulty, limit, offset)
}

func (u *assessmentUsecase) GetAssessment(ctx context.Context, id string) (*domain.AssessmentDetailDTO, error) {
	return u.repo.GetAssessmentByID(ctx, id, true)
}

func (u *assessmentUsecase) SubmitAttempt(ctx context.Context, userID, assessmentID string, req *domain.SubmitAssessmentRequest) (*domain.AssessmentResultDTO, error) {
	assessment, err := u.repo.GetAssessmentByID(ctx, assessmentID, false)
	if err != nil {
		return nil, errors.New("assessment not found")
	}

	_, correctMap, pointsMap, err := u.repo.GetQuestionsByAssessmentID(ctx, assessmentID)
	if err != nil {
		return nil, err
	}

	totalPoints := 0
	scoredPoints := 0

	for qID, correctAns := range correctMap {
		pts := pointsMap[qID]
		if pts <= 0 {
			pts = 1
		}
		totalPoints += pts

		userAns := strings.ToUpper(strings.TrimSpace(req.Answers[qID]))
		if userAns != "" && userAns == strings.ToUpper(correctAns) {
			scoredPoints += pts
		}
	}

	scorePercent := 0
	if totalPoints > 0 {
		scorePercent = int((float64(scoredPoints) / float64(totalPoints)) * 100.0)
	}
	isPassed := scorePercent >= assessment.PassingScorePercent

	answersJSON, _ := json.Marshal(req.Answers)

	result := &domain.AssessmentResultDTO{
		AssessmentID: assessmentID,
		ScorePercent: scorePercent,
		PointsScored: scoredPoints,
		TotalPoints:  totalPoints,
		IsPassed:     isPassed,
	}

	if err := u.repo.SaveAttempt(ctx, result, string(answersJSON), userID); err != nil {
		return nil, err
	}

	logger.Log.Info("Assessment attempt submitted",
		zap.String("user_id", userID),
		zap.String("assessment_id", assessmentID),
		zap.Int("score_percent", scorePercent),
		zap.Bool("is_passed", isPassed),
	)

	return result, nil
}

func (u *assessmentUsecase) ListMyAttempts(ctx context.Context, userID string) ([]domain.AssessmentAttemptHistoryItem, error) {
	return u.repo.ListUserAttempts(ctx, userID)
}
