package repository

import (
	"context"
	"encoding/json"

	"promentor/internal/insights/domain"
	"promentor/pkg/vector"

	"gorm.io/gorm"
)

type postgresInsightsRepo struct{ db *gorm.DB }

func NewPostgresInsightsRepository(db *gorm.DB) domain.InsightsRepository {
	return &postgresInsightsRepo{db: db}
}

func (r *postgresInsightsRepo) GetProfileSkillVector(ctx context.Context, userID string) ([]float64, error) {
	var row struct{ SkillVector string }
	if err := r.db.WithContext(ctx).Table("profiles").Select("skill_vector").
		Where("user_id = ?", userID).First(&row).Error; err != nil {
		return nil, err
	}
	if row.SkillVector == "" {
		return nil, nil
	}
	return vector.StringToVector(row.SkillVector), nil
}

func (r *postgresInsightsRepo) GetGoalVector(ctx context.Context, userID string) ([]float64, error) {
	var row struct{ GoalVector string }
	if err := r.db.WithContext(ctx).Table("profiles").Select("goal_vector").
		Where("user_id = ?", userID).First(&row).Error; err != nil {
		return nil, err
	}
	if row.GoalVector == "" {
		return nil, nil
	}
	return vector.StringToVector(row.GoalVector), nil
}

func (r *postgresInsightsRepo) GetSessionNoteVectors(ctx context.Context, sessionID string) ([][]float64, error) {
	var rows []struct{ EmbeddingVector string }
	if err := r.db.WithContext(ctx).Table("session_vectors").Select("embedding_vector").
		Where("session_id = ?", sessionID).Find(&rows).Error; err != nil {
		return nil, err
	}
	var vecs [][]float64
	for _, row := range rows {
		v := vector.StringToVector(row.EmbeddingVector)
		if v != nil {
			vecs = append(vecs, v)
		}
	}
	return vecs, nil
}

func (r *postgresInsightsRepo) GetAllSessionNoteVectors(ctx context.Context) (map[string][]float64, error) {
	var rows []struct {
		SessionID       string
		EmbeddingVector string
	}
	if err := r.db.WithContext(ctx).Table("session_vectors").Select("session_id, embedding_vector").
		Limit(2000).Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make(map[string][]float64)
	for _, row := range rows {
		v := vector.StringToVector(row.EmbeddingVector)
		if v == nil {
			continue
		}
		// Average vectors for the same session
		if existing, ok := result[row.SessionID]; ok {
			for i := range v {
				existing[i] += v[i]
			}
			result[row.SessionID] = existing
		} else {
			result[row.SessionID] = v
		}
	}
	return result, nil
}

func (r *postgresInsightsRepo) GetGoalCompletionHistory(ctx context.Context, mentorID string) ([]float64, error) {
	var rows []struct {
		MenteeScore int
		MentorScore int
	}
	if err := r.db.WithContext(ctx).Table("session_goals").
		Joins("JOIN sessions ON sessions.id = session_goals.session_id").
		Where("sessions.mentor_id = ? AND sessions.status = ?", mentorID, "completed").
		Select("session_goals.mentee_score, session_goals.mentor_score").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	scores := make([]float64, 0, len(rows))
	for _, row := range rows {
		if row.MenteeScore > 0 && row.MentorScore > 0 {
			scores = append(scores, float64(row.MenteeScore+row.MentorScore)/10.0)
		}
	}
	return scores, nil
}

func (r *postgresInsightsRepo) GetContentVectors(ctx context.Context, limit int) ([]domain.FeedItem, [][]float64, error) {
	var rows []struct {
		ContentID       string
		Title           string
		EmbeddingVector string
	}
	if err := r.db.WithContext(ctx).Table("content_vectors").
		Joins("JOIN content ON content.id = content_vectors.content_id").
		Select("content_vectors.content_id, content.title, content_vectors.embedding_vector").
		Limit(limit).Find(&rows).Error; err != nil {
		return nil, nil, err
	}
	items := make([]domain.FeedItem, 0, len(rows))
	vecs := make([][]float64, 0, len(rows))
	for _, row := range rows {
		v := vector.StringToVector(row.EmbeddingVector)
		if v == nil {
			continue
		}
		items = append(items, domain.FeedItem{ContentID: row.ContentID, Title: row.Title})
		vecs = append(vecs, v)
	}
	return items, vecs, nil
}

func (r *postgresInsightsRepo) GetSessionNoteText(ctx context.Context, sessionID string) (string, error) {
	var rows []struct{ Content string }
	if err := r.db.WithContext(ctx).Table("session_notes").Select("content").
		Where("session_id = ?", sessionID).Find(&rows).Error; err != nil {
		return "", err
	}
	combined := ""
	for _, row := range rows {
		combined += row.Content + "\n"
	}
	return combined, nil
}

func (r *postgresInsightsRepo) GetFitScore(ctx context.Context, mentorID, menteeID string) (*domain.FitScore, error) {
	var row struct {
		MentorID string
		MenteeID string
		Score    float64
	}
	if err := r.db.WithContext(ctx).Table("session_fit_scores").
		Where("mentor_id = ? AND mentee_id = ?", mentorID, menteeID).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &domain.FitScore{MentorID: row.MentorID, MenteeID: row.MenteeID, Score: row.Score, Label: fitLabel(row.Score)}, nil
}

func (r *postgresInsightsRepo) UpsertFitScore(ctx context.Context, fs *domain.FitScore) error {
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO session_fit_scores (id, mentor_id, mentee_id, score, computed_at)
		VALUES (gen_random_uuid(), ?, ?, ?, NOW())
		ON CONFLICT (mentor_id, mentee_id) DO UPDATE SET score = EXCLUDED.score, computed_at = NOW()
	`, fs.MentorID, fs.MenteeID, fs.Score).Error
}

func (r *postgresInsightsRepo) GetAggregateSearchDemandVector(ctx context.Context) ([]float64, error) {
	// Aggregate goal vectors across all mentees as a proxy for demand
	var rows []struct{ GoalVector string }
	if err := r.db.WithContext(ctx).Table("profiles").Select("goal_vector").
		Where("goal_vector IS NOT NULL AND goal_vector != ''").
		Limit(500).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	dim := vector.DefaultVectorDim
	sum := make([]float64, dim)
	count := 0
	for _, row := range rows {
		v := vector.StringToVector(row.GoalVector)
		if len(v) != dim {
			continue
		}
		for i, x := range v {
			sum[i] += x
		}
		count++
	}
	if count == 0 {
		return nil, nil
	}
	for i := range sum {
		sum[i] /= float64(count)
	}
	return sum, nil
}

func (r *postgresInsightsRepo) UpsertContentVector(ctx context.Context, contentID string, vec []float64) error {
	vecStr := vector.VectorToString(vec)
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO content_vectors (id, content_id, embedding_vector, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, NOW(), NOW())
		ON CONFLICT (content_id) DO UPDATE SET embedding_vector = EXCLUDED.embedding_vector, updated_at = NOW()
	`, contentID, vecStr).Error
}

// fitLabel converts a cosine similarity score to a human-readable label.
func fitLabel(score float64) string {
	switch {
	case score >= 0.8:
		return "excellent"
	case score >= 0.6:
		return "good"
	case score >= 0.4:
		return "fair"
	default:
		return "low"
	}
}

// positiveWords and negativeWords are used for local sentiment density scoring.
var positiveWords = toSet([]string{
	"great", "excellent", "helpful", "insightful", "clear", "amazing", "good", "brilliant",
	"fantastic", "productive", "motivated", "inspiring", "learned", "progress", "achieved",
	"solved", "understood", "effective", "valuable", "awesome", "confident", "improved",
})

var negativeWords = toSet([]string{
	"confused", "unclear", "difficult", "struggled", "lost", "frustrated", "poor",
	"unprepared", "late", "cancelled", "disappointing", "unhelpful", "boring",
	"slow", "distracted", "disconnected", "missed", "failed",
})

func toSet(words []string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// ScoreSentiment computes positive/negative density from note text.
func ScoreSentiment(text string) (pos, neg float64) {
	tokens := splitWords(text)
	if len(tokens) == 0 {
		return 0, 0
	}
	var posCount, negCount float64
	for _, t := range tokens {
		if positiveWords[t] {
			posCount++
		}
		if negativeWords[t] {
			negCount++
		}
	}
	total := float64(len(tokens))
	return posCount / total, negCount / total
}

func splitWords(text string) []string {
	var result []string
	word := []byte{}
	for i := 0; i < len(text); i++ {
		c := text[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			if c >= 'A' && c <= 'Z' {
				c += 32 // to lower
			}
			word = append(word, c)
		} else if len(word) > 0 {
			result = append(result, string(word))
			word = word[:0]
		}
	}
	if len(word) > 0 {
		result = append(result, string(word))
	}
	return result
}

// Ensure json import doesn't cause issues.
var _ = json.Marshal
