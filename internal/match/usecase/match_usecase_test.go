package usecase

import (
	"context"
	"testing"

	"promentor/internal/match/domain"
	"promentor/pkg/models"
)

type mockMatchRepo struct {
	mentors []domain.Mentor
}

func (m *mockMatchRepo) SearchMentors(ctx context.Context, criteria domain.SearchCriteria) ([]domain.Mentor, error) {
	return m.mentors, nil
}
func (m *mockMatchRepo) AddFavorite(ctx context.Context, menteeID, mentorID string) error {
	return nil
}
func (m *mockMatchRepo) RemoveFavorite(ctx context.Context, menteeID, mentorID string) error {
	return nil
}
func (m *mockMatchRepo) GetFavorites(ctx context.Context, menteeID string) ([]domain.Mentor, error) {
	return m.mentors, nil
}
func (m *mockMatchRepo) IsFavorite(ctx context.Context, menteeID, mentorID string) (bool, error) {
	return false, nil
}
func (m *mockMatchRepo) GetMentorBadges(ctx context.Context, mentorID string) ([]domain.Badge, error) {
	return []domain.Badge{{ID: "b1", Name: "Top Rated"}}, nil
}
func (m *mockMatchRepo) AwardBadge(ctx context.Context, mentorID, badgeID, awardedBy string) error {
	return nil
}
func (m *mockMatchRepo) ListAllBadges(ctx context.Context) ([]domain.Badge, error) {
	return nil, nil
}
func (m *mockMatchRepo) GetRelationship(ctx context.Context, mentorID, menteeID string) (*domain.MentorRelationship, error) {
	return &domain.MentorRelationship{MentorID: mentorID, MenteeID: menteeID, TotalSessions: 5}, nil
}
func (m *mockMatchRepo) UpdateRelationship(ctx context.Context, mentorID, menteeID string, spendDelta int64) error {
	return nil
}
func (m *mockMatchRepo) GetMentorCalendar(ctx context.Context, mentorID string) ([]domain.MentorCalendarSlot, error) {
	return []domain.MentorCalendarSlot{{DayOfWeek: 1, StartTime: "09:00", EndTime: "17:00"}}, nil
}
func (m *mockMatchRepo) CreateSkillTree(ctx context.Context, tree *models.SkillTree, nodes []models.SkillNode) error {
	tree.ID = "tree-1"
	return nil
}
func (m *mockMatchRepo) ListSkillTrees(ctx context.Context, domainFilter string) ([]models.SkillTree, error) {
	return []models.SkillTree{{ID: "tree-1", Title: "Backend Go", Domain: "Tech"}}, nil
}
func (m *mockMatchRepo) GetSkillTree(ctx context.Context, treeID string) (*models.SkillTree, []models.SkillNode, error) {
	return &models.SkillTree{ID: treeID, Title: "Backend Go", Domain: "Tech"}, []models.SkillNode{{ID: "n1", TreeID: treeID, Title: "Syntax"}}, nil
}
func (m *mockMatchRepo) GetUserSkillProgress(ctx context.Context, userID, treeID string) ([]models.UserSkillProgress, error) {
	return []models.UserSkillProgress{}, nil
}
func (m *mockMatchRepo) UpdateNodeProgress(ctx context.Context, userID, nodeID, status string) error {
	return nil
}
func (m *mockMatchRepo) CreateStudyCircle(ctx context.Context, circle *models.StudyCircle) error {
	circle.ID = "circle-1"
	return nil
}
func (m *mockMatchRepo) ListStudyCircles(ctx context.Context, topic string) ([]models.StudyCircle, error) {
	return []models.StudyCircle{{ID: "circle-1", Name: "Go Study", Topic: "Tech"}}, nil
}
func (m *mockMatchRepo) GetStudyCircleByID(ctx context.Context, id string) (*models.StudyCircle, error) {
	return &models.StudyCircle{ID: id, Name: "Go Study", Topic: "Tech"}, nil
}
func (m *mockMatchRepo) JoinStudyCircle(ctx context.Context, member *models.CircleMember) error {
	return nil
}
func (m *mockMatchRepo) LeaveStudyCircle(ctx context.Context, circleID, userID string) error {
	return nil
}
func (m *mockMatchRepo) GetCircleMembers(ctx context.Context, circleID string) ([]models.CircleMember, error) {
	return []models.CircleMember{{CircleID: circleID, UserID: "u1", Role: "lead"}}, nil
}
func (m *mockMatchRepo) IsCircleMember(ctx context.Context, circleID, userID string) (bool, error) {
	return false, nil
}
func (m *mockMatchRepo) GetCircleMemberCount(ctx context.Context, circleID string) (int, error) {
	return 1, nil
}


func TestMatchScoringAlgorithm(t *testing.T) {
	mockRepo := &mockMatchRepo{
		mentors: []domain.Mentor{
			{
				ID:              "1",
				UserID:          "u1",
				FirstName:       "Alice",
				Industry:        "Tech",
				ExperienceLevel: "senior",
				Skills:          "golang, kubernetes, system design",
				AverageRating:   4.8,
				ReviewCount:     12,
			},
			{
				ID:              "2",
				UserID:          "u2",
				FirstName:       "Bob",
				Industry:        "Finance",
				ExperienceLevel: "mid",
				Skills:          "python, data analysis",
				AverageRating:   3.5,
				ReviewCount:     2,
			},
		},
	}

	uc := NewMatchUsecase(mockRepo)
	results, err := uc.GetMatchingMentors(context.Background(), domain.SearchCriteria{
		Industry:        "Tech",
		ExperienceLevel: "senior",
		Skills:          "golang, kubernetes",
		UseVector:       true,
		GoalText:        "learn golang and distributed systems",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 mentors, got %d", len(results))
	}

	// Alice should be ranked first with a high match score
	if results[0].FirstName != "Alice" {
		t.Errorf("expected Alice first, got %s", results[0].FirstName)
	}
	if results[0].MatchScore <= results[1].MatchScore {
		t.Errorf("expected Alice score (%d) > Bob score (%d)", results[0].MatchScore, results[1].MatchScore)
	}
}

func TestGuidedGoalSearch(t *testing.T) {
	mockRepo := &mockMatchRepo{
		mentors: []domain.Mentor{
			{
				ID:        "1",
				UserID:    "u1",
				FirstName: "Alice",
				Industry:  "Tech",
				Skills:    "golang",
			},
		},
	}
	uc := NewMatchUsecase(mockRepo)
	mentors, err := uc.GuidedGoalSearch(context.Background(), domain.GuidedSearchRequest{
		GoalDescription: "Master cloud backend in Go",
		TargetIndustry:  "Tech",
		MaxBudgetHourly: 10000,
	})
	if err != nil || len(mentors) == 0 {
		t.Fatalf("expected mentors returned, got %v (err: %v)", mentors, err)
	}
}
