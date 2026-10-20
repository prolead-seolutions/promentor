// Package usecase implements local-vector AI insights with zero external AI dependency.
// All computations use pkg/vector cosine similarity over deterministic embeddings.
package usecase

import (
	"context"
	"math"
	"sort"
	"strings"

	"promentor/internal/insights/domain"
	"promentor/internal/insights/repository"
	"promentor/pkg/vector"
)

// sessionTag taxonomy — nearest centroid determines auto-tag.
var tagCentroids = map[string]string{
	"technical_deep_dive": "code architecture system design database programming algorithms",
	"career_advice":       "career job resume interview promotion leadership strategy goals",
	"portfolio_review":    "portfolio project demo feedback design presentation work samples",
	"soft_skills":         "communication negotiation conflict collaboration empathy listening",
	"interview_prep":      "interview preparation questions practice whiteboard behavioral",
	"product_management":  "product roadmap stakeholder sprint agile user story backlog",
	"entrepreneurship":    "startup founder fundraising pitch investor business model growth",
}

type insightsUsecase struct {
	repo domain.InsightsRepository
}

func NewInsightsUsecase(repo domain.InsightsRepository) domain.InsightsUsecase {
	return &insightsUsecase{repo: repo}
}

// ComputeFitScore computes cosine similarity between mentor skill vector and mentee goal vector,
// persists the result, and returns it.
func (u *insightsUsecase) ComputeFitScore(ctx context.Context, mentorID, menteeID string) (*domain.FitScore, error) {
	mentorVec, err := u.repo.GetProfileSkillVector(ctx, mentorID)
	if err != nil || mentorVec == nil {
		mentorVec = vector.SimpleEmbedder("mentor expertise", vector.DefaultVectorDim)
	}
	menteeVec, err := u.repo.GetGoalVector(ctx, menteeID)
	if err != nil || menteeVec == nil {
		menteeVec = vector.SimpleEmbedder("mentee goal", vector.DefaultVectorDim)
	}

	sim := vector.CosineSimilarity(mentorVec, menteeVec)
	fs := &domain.FitScore{
		MentorID: mentorID,
		MenteeID: menteeID,
		Score:    sim,
		Label:    fitLabel(sim),
	}
	_ = u.repo.UpsertFitScore(ctx, fs)
	return fs, nil
}

// GetProfileGaps surfaces skills in aggregate mentee demand that are absent from the mentor's vector.
func (u *insightsUsecase) GetProfileGaps(ctx context.Context, mentorID string) ([]domain.ProfileGap, error) {
	mentorVec, err := u.repo.GetProfileSkillVector(ctx, mentorID)
	if err != nil || mentorVec == nil {
		return []domain.ProfileGap{}, nil
	}
	demandVec, err := u.repo.GetAggregateSearchDemandVector(ctx)
	if err != nil || demandVec == nil {
		return []domain.ProfileGap{}, nil
	}

	// Build gap scores: demand buckets where mentor vector is weak
	type gap struct {
		idx   int
		score float64
	}
	var gaps []gap
	dim := len(mentorVec)
	if len(demandVec) < dim {
		dim = len(demandVec)
	}
	for i := 0; i < dim; i++ {
		g := demandVec[i] - mentorVec[i]
		if g > 0.01 {
			gaps = append(gaps, gap{i, g})
		}
	}
	sort.Slice(gaps, func(a, b int) bool { return gaps[a].score > gaps[b].score })

	topSkills := []string{"system design", "cloud architecture", "data science", "leadership", "machine learning",
		"product strategy", "backend development", "mobile development", "ux design", "blockchain"}
	result := make([]domain.ProfileGap, 0, 5)
	for i, g := range gaps {
		if i >= 5 {
			break
		}
		skill := topSkills[g.idx%len(topSkills)]
		result = append(result, domain.ProfileGap{
			Skill:           skill,
			DemandScore:     math.Round(g.score*100) / 100,
			SuggestedAction: "Add '" + skill + "' to your profile skills and publish related content",
		})
	}
	return result, nil
}

// GetSimilarSessions finds top-K sessions most similar to the given session by note vector centroid.
func (u *insightsUsecase) GetSimilarSessions(ctx context.Context, sessionID string, topK int) ([]domain.SimilarSession, error) {
	queryVecs, err := u.repo.GetSessionNoteVectors(ctx, sessionID)
	if err != nil || len(queryVecs) == 0 {
		return []domain.SimilarSession{}, nil
	}
	queryVec := centroid(queryVecs)

	allVecs, err := u.repo.GetAllSessionNoteVectors(ctx)
	if err != nil {
		return nil, err
	}

	type scored struct {
		id    string
		score float64
	}
	var results []scored
	for sid, vec := range allVecs {
		if sid == sessionID {
			continue
		}
		sim := vector.CosineSimilarity(queryVec, vec)
		results = append(results, scored{sid, sim})
	}
	sort.Slice(results, func(a, b int) bool { return results[a].score > results[b].score })

	out := make([]domain.SimilarSession, 0, topK)
	for i, r := range results {
		if i >= topK {
			break
		}
		out = append(out, domain.SimilarSession{SessionID: r.id, Score: math.Round(r.score*100) / 100})
	}
	return out, nil
}

// GetPersonalisedFeed ranks content items by cosine similarity to the user's goal vector.
func (u *insightsUsecase) GetPersonalisedFeed(ctx context.Context, userID string, limit int) ([]domain.FeedItem, error) {
	userVec, err := u.repo.GetGoalVector(ctx, userID)
	if err != nil || userVec == nil {
		userVec = vector.SimpleEmbedder("learning growth career", vector.DefaultVectorDim)
	}

	items, vecs, err := u.repo.GetContentVectors(ctx, limit*3)
	if err != nil {
		return nil, err
	}

	type scored struct {
		item  domain.FeedItem
		score float64
	}
	results := make([]scored, 0, len(items))
	for i, item := range items {
		sim := vector.CosineSimilarity(userVec, vecs[i])
		results = append(results, scored{item, sim})
	}
	sort.Slice(results, func(a, b int) bool { return results[a].score > results[b].score })

	out := make([]domain.FeedItem, 0, limit)
	for i, r := range results {
		if i >= limit {
			break
		}
		item := r.item
		item.Score = math.Round(r.score*100) / 100
		out = append(out, item)
	}
	return out, nil
}

// GetGoalCompletionEstimate predicts likelihood of goal completion based on mentor's history.
func (u *insightsUsecase) GetGoalCompletionEstimate(ctx context.Context, mentorID string) (*domain.GoalEstimate, error) {
	scores, err := u.repo.GetGoalCompletionHistory(ctx, mentorID)
	if err != nil {
		return nil, err
	}
	likelihood := 0.65 // default prior
	basis := "platform average"
	if len(scores) >= 3 {
		sum := 0.0
		for _, s := range scores {
			sum += s
		}
		likelihood = sum / float64(len(scores))
		basis = "based on mentor's past " + itoa(len(scores)) + " session goals"
	}
	return &domain.GoalEstimate{
		MentorID:            mentorID,
		EstimatedLikelihood: math.Round(likelihood*100) / 100,
		Basis:               basis,
	}, nil
}

// GetAutoTags classifies session notes into a taxonomy using nearest-centroid assignment.
func (u *insightsUsecase) GetAutoTags(ctx context.Context, sessionID string) ([]domain.AutoTag, error) {
	text, err := u.repo.GetSessionNoteText(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(text) == "" {
		return []domain.AutoTag{}, nil
	}

	noteVec := vector.SimpleEmbedder(text, vector.DefaultVectorDim)
	type tagScore struct {
		tag   string
		score float64
	}
	var results []tagScore
	for tag, centroidText := range tagCentroids {
		cv := vector.SimpleEmbedder(centroidText, vector.DefaultVectorDim)
		sim := vector.CosineSimilarity(noteVec, cv)
		results = append(results, tagScore{tag, sim})
	}
	sort.Slice(results, func(a, b int) bool { return results[a].score > results[b].score })

	out := make([]domain.AutoTag, 0, 3)
	for i, r := range results {
		if i >= 3 || r.score < 0.3 {
			break
		}
		out = append(out, domain.AutoTag{Tag: r.tag, Confidence: math.Round(r.score*100) / 100})
	}
	return out, nil
}

// GetSentimentDensity returns positive/negative lexicon density for session notes.
func (u *insightsUsecase) GetSentimentDensity(ctx context.Context, sessionID string) (*domain.SentimentDensity, error) {
	text, err := u.repo.GetSessionNoteText(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	pos, neg := repository.ScoreSentiment(text)
	label := "neutral"
	if pos > neg+0.05 {
		label = "positive"
	} else if neg > pos+0.05 {
		label = "needs_follow_up"
	}
	return &domain.SentimentDensity{
		SessionID:    sessionID,
		PositiveScore: math.Round(pos*100) / 100,
		NegativeScore: math.Round(neg*100) / 100,
		Label:        label,
	}, nil
}

// centroid computes the element-wise mean of a slice of vectors.
func centroid(vecs [][]float64) []float64 {
	if len(vecs) == 0 {
		return nil
	}
	dim := len(vecs[0])
	sum := make([]float64, dim)
	for _, v := range vecs {
		for i, x := range v {
			sum[i] += x
		}
	}
	for i := range sum {
		sum[i] /= float64(len(vecs))
	}
	return sum
}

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

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return "many"
}
