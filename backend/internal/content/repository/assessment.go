package repository

import (
	"context"
	"time"

	"promentor/internal/content/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type postgresAssessmentRepository struct {
	db *gorm.DB
}

func NewPostgresAssessmentRepository(db *gorm.DB) domain.AssessmentRepository {
	return &postgresAssessmentRepository{db: db}
}

func (r *postgresAssessmentRepository) CreateAssessment(ctx context.Context, a *domain.AssessmentDetailDTO, questions []domain.CreateAssessmentQuestionInput) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		asm := models.SkillAssessment{
			CreatorID:           a.CreatorID,
			Title:               a.Title,
			Description:         a.Description,
			SkillCategory:       a.SkillCategory,
			Difficulty:          a.Difficulty,
			TimeLimitMinutes:    a.TimeLimitMinutes,
			PassingScorePercent: a.PassingScorePercent,
			IsActive:            true,
		}
		if err := tx.Create(&asm).Error; err != nil {
			return err
		}
		a.ID = asm.ID
		a.CreatedAt = asm.CreatedAt

		for i, q := range questions {
			pts := q.Points
			if pts <= 0 {
				pts = 1
			}
			qModel := models.AssessmentQuestion{
				AssessmentID:  asm.ID,
				QuestionText:  q.QuestionText,
				OptionA:       q.OptionA,
				OptionB:       q.OptionB,
				OptionC:       q.OptionC,
				OptionD:       q.OptionD,
				CorrectOption: q.CorrectOption,
				Explanation:   q.Explanation,
				Points:        pts,
				OrderIndex:    i + 1,
			}
			if err := tx.Create(&qModel).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresAssessmentRepository) ListAssessments(ctx context.Context, category, difficulty string, limit, offset int) ([]domain.AssessmentDetailDTO, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.SkillAssessment{}).Where("is_active = true")
	if category != "" {
		q = q.Where("skill_category = ?", category)
	}
	if difficulty != "" {
		q = q.Where("difficulty = ?", difficulty)
	}

	var total int64
	q.Count(&total)

	var rows []models.SkillAssessment
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	res := make([]domain.AssessmentDetailDTO, len(rows))
	for i, row := range rows {
		var qCount int64
		r.db.WithContext(ctx).Model(&models.AssessmentQuestion{}).Where("assessment_id = ?", row.ID).Count(&qCount)

		res[i] = domain.AssessmentDetailDTO{
			ID:                  row.ID,
			CreatorID:           row.CreatorID,
			Title:               row.Title,
			Description:         row.Description,
			SkillCategory:       row.SkillCategory,
			Difficulty:          row.Difficulty,
			TimeLimitMinutes:    row.TimeLimitMinutes,
			PassingScorePercent: row.PassingScorePercent,
			QuestionsCount:      int(qCount),
			CreatedAt:           row.CreatedAt,
		}
	}
	return res, total, nil
}

func (r *postgresAssessmentRepository) GetAssessmentByID(ctx context.Context, id string, includeQuestions bool) (*domain.AssessmentDetailDTO, error) {
	var row models.SkillAssessment
	if err := r.db.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		return nil, err
	}

	dto := &domain.AssessmentDetailDTO{
		ID:                  row.ID,
		CreatorID:           row.CreatorID,
		Title:               row.Title,
		Description:         row.Description,
		SkillCategory:       row.SkillCategory,
		Difficulty:          row.Difficulty,
		TimeLimitMinutes:    row.TimeLimitMinutes,
		PassingScorePercent: row.PassingScorePercent,
		CreatedAt:           row.CreatedAt,
	}

	if includeQuestions {
		var qRows []models.AssessmentQuestion
		_ = r.db.WithContext(ctx).Where("assessment_id = ?", id).Order("order_index ASC").Find(&qRows).Error
		dto.QuestionsCount = len(qRows)
		dto.Questions = make([]domain.AssessmentQuestionDTO, len(qRows))
		for i, q := range qRows {
			dto.Questions[i] = domain.AssessmentQuestionDTO{
				ID:           q.ID,
				QuestionText: q.QuestionText,
				OptionA:      q.OptionA,
				OptionB:      q.OptionB,
				OptionC:      q.OptionC,
				OptionD:      q.OptionD,
				Points:       q.Points,
				OrderIndex:   q.OrderIndex,
			}
		}
	}
	return dto, nil
}

func (r *postgresAssessmentRepository) GetQuestionsByAssessmentID(ctx context.Context, assessmentID string) ([]domain.AssessmentQuestionDTO, map[string]string, map[string]int, error) {
	var rows []models.AssessmentQuestion
	if err := r.db.WithContext(ctx).Where("assessment_id = ?", assessmentID).Order("order_index ASC").Find(&rows).Error; err != nil {
		return nil, nil, nil, err
	}

	questions := make([]domain.AssessmentQuestionDTO, len(rows))
	correctMap := make(map[string]string)
	pointsMap := make(map[string]int)

	for i, row := range rows {
		questions[i] = domain.AssessmentQuestionDTO{
			ID:           row.ID,
			QuestionText: row.QuestionText,
			OptionA:      row.OptionA,
			OptionB:      row.OptionB,
			OptionC:      row.OptionC,
			OptionD:      row.OptionD,
			Points:       row.Points,
			OrderIndex:   row.OrderIndex,
		}
		correctMap[row.ID] = row.CorrectOption
		pointsMap[row.ID] = row.Points
	}

	return questions, correctMap, pointsMap, nil
}

func (r *postgresAssessmentRepository) SaveAttempt(ctx context.Context, attempt *domain.AssessmentResultDTO, answersJSON string, userID string) error {
	m := models.UserAssessmentAttempt{
		AssessmentID: attempt.AssessmentID,
		UserID:       userID,
		ScorePercent: attempt.ScorePercent,
		PointsScored: attempt.PointsScored,
		TotalPoints:  attempt.TotalPoints,
		IsPassed:     attempt.IsPassed,
		AnswersJSON:  answersJSON,
		CompletedAt:  time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	attempt.AttemptID = m.ID
	attempt.CompletedAt = m.CompletedAt
	return nil
}

func (r *postgresAssessmentRepository) ListUserAttempts(ctx context.Context, userID string) ([]domain.AssessmentAttemptHistoryItem, error) {
	type attemptRow struct {
		ID            string
		AssessmentID  string
		Title         string
		SkillCategory string
		ScorePercent  int
		IsPassed      bool
		CompletedAt   time.Time
	}

	var rows []attemptRow
	err := r.db.WithContext(ctx).Table("user_assessment_attempts a").
		Select("a.id, a.assessment_id, s.title, s.skill_category, a.score_percent, a.is_passed, a.completed_at").
		Joins("JOIN skill_assessments s ON s.id = a.assessment_id").
		Where("a.user_id = ?", userID).
		Order("a.completed_at DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	res := make([]domain.AssessmentAttemptHistoryItem, len(rows))
	for i, r := range rows {
		res[i] = domain.AssessmentAttemptHistoryItem{
			AttemptID:       r.ID,
			AssessmentID:    r.AssessmentID,
			AssessmentTitle: r.Title,
			SkillCategory:   r.SkillCategory,
			ScorePercent:    r.ScorePercent,
			IsPassed:        r.IsPassed,
			CompletedAt:     r.CompletedAt,
		}
	}
	return res, nil
}
