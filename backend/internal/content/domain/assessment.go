package domain

import (
	"context"
	"time"
)

type CreateAssessmentQuestionInput struct {
	QuestionText  string `json:"question_text"`
	OptionA       string `json:"option_a"`
	OptionB       string `json:"option_b"`
	OptionC       string `json:"option_c"`
	OptionD       string `json:"option_d"`
	CorrectOption string `json:"correct_option"` // "A", "B", "C", "D"
	Explanation   string `json:"explanation"`
	Points        int    `json:"points"`
}

type CreateAssessmentRequest struct {
	Title               string                          `json:"title"`
	Description         string                          `json:"description"`
	SkillCategory       string                          `json:"skill_category"`
	Difficulty          string                          `json:"difficulty"` // "beginner", "intermediate", "advanced"
	TimeLimitMinutes    int                             `json:"time_limit_minutes"`
	PassingScorePercent int                             `json:"passing_score_percent"`
	Questions           []CreateAssessmentQuestionInput `json:"questions"`
}

type AssessmentQuestionDTO struct {
	ID           string `json:"id"`
	QuestionText string `json:"question_text"`
	OptionA      string `json:"option_a"`
	OptionB      string `json:"option_b"`
	OptionC      string `json:"option_c"`
	OptionD      string `json:"option_d"`
	Points       int    `json:"points"`
	OrderIndex   int    `json:"order_index"`
}

type AssessmentDetailDTO struct {
	ID                  string                  `json:"id"`
	CreatorID           string                  `json:"creator_id"`
	Title               string                  `json:"title"`
	Description         string                  `json:"description"`
	SkillCategory       string                  `json:"skill_category"`
	Difficulty          string                  `json:"difficulty"`
	TimeLimitMinutes    int                     `json:"time_limit_minutes"`
	PassingScorePercent int                     `json:"passing_score_percent"`
	QuestionsCount      int                     `json:"questions_count"`
	Questions           []AssessmentQuestionDTO `json:"questions,omitempty"`
	CreatedAt           time.Time               `json:"created_at"`
}

type SubmitAssessmentRequest struct {
	Answers map[string]string `json:"answers"` // questionID -> "A"|"B"|"C"|"D"
}

type AssessmentResultDTO struct {
	AttemptID    string    `json:"attempt_id"`
	AssessmentID string    `json:"assessment_id"`
	ScorePercent int       `json:"score_percent"`
	PointsScored int       `json:"points_scored"`
	TotalPoints  int       `json:"total_points"`
	IsPassed     bool      `json:"is_passed"`
	CompletedAt  time.Time `json:"completed_at"`
}

type AssessmentAttemptHistoryItem struct {
	AttemptID       string    `json:"attempt_id"`
	AssessmentID    string    `json:"assessment_id"`
	AssessmentTitle string    `json:"assessment_title"`
	SkillCategory   string    `json:"skill_category"`
	ScorePercent    int       `json:"score_percent"`
	IsPassed        bool      `json:"is_passed"`
	CompletedAt     time.Time `json:"completed_at"`
}

type AssessmentRepository interface {
	CreateAssessment(ctx context.Context, a *AssessmentDetailDTO, questions []CreateAssessmentQuestionInput) error
	ListAssessments(ctx context.Context, category, difficulty string, limit, offset int) ([]AssessmentDetailDTO, int64, error)
	GetAssessmentByID(ctx context.Context, id string, includeQuestions bool) (*AssessmentDetailDTO, error)
	GetQuestionsByAssessmentID(ctx context.Context, assessmentID string) ([]AssessmentQuestionDTO, map[string]string, map[string]int, error)
	SaveAttempt(ctx context.Context, attempt *AssessmentResultDTO, answersJSON string, userID string) error
	ListUserAttempts(ctx context.Context, userID string) ([]AssessmentAttemptHistoryItem, error)
}

type AssessmentUsecase interface {
	CreateAssessment(ctx context.Context, creatorID string, req *CreateAssessmentRequest) (*AssessmentDetailDTO, error)
	ListAssessments(ctx context.Context, category, difficulty string, limit, offset int) ([]AssessmentDetailDTO, int64, error)
	GetAssessment(ctx context.Context, id string) (*AssessmentDetailDTO, error)
	SubmitAttempt(ctx context.Context, userID, assessmentID string, req *SubmitAssessmentRequest) (*AssessmentResultDTO, error)
	ListMyAttempts(ctx context.Context, userID string) ([]AssessmentAttemptHistoryItem, error)
}
