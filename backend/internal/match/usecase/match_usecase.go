package usecase

import (
	"context"
	"sort"
	"strings"

	"promentor/internal/match/domain"
	"promentor/pkg/models"
	"promentor/pkg/vector"
)

type matchUsecase struct {
	repo domain.MatchRepository
}

func NewMatchUsecase(r domain.MatchRepository) domain.MatchUsecase {
	return &matchUsecase{
		repo: r,
	}
}

func (u *matchUsecase) GetMatchingMentors(ctx context.Context, criteria domain.SearchCriteria) ([]domain.Mentor, error) {
	mentors, err := u.repo.SearchMentors(ctx, criteria)
	if err != nil {
		return nil, err
	}

	searchSkills := parseTokens(criteria.Skills)

	var queryVec []float64
	if criteria.UseVector || criteria.GoalText != "" {
		textToEmbed := criteria.GoalText
		if textToEmbed == "" {
			textToEmbed = criteria.Query + " " + criteria.Skills + " " + criteria.Industry
		}
		queryVec = vector.SimpleEmbedder(textToEmbed, vector.DefaultVectorDim)
	}

	for i := range mentors {
		score := 0

		// If vector matching is active, calculate cosine similarity between query and mentor bio/skills
		if len(queryVec) > 0 {
			mentorText := mentors[i].Bio + " " + mentors[i].Skills + " " + mentors[i].Industry
			mentorVec := vector.SimpleEmbedder(mentorText, vector.DefaultVectorDim)
			sim := vector.CosineSimilarity(queryVec, mentorVec)
			if sim > 0 {
				score += int(sim * 50) // up to 50 pts for vector semantic similarity
			}
		}

		// 1. Industry Match (up to 25 points)
		if criteria.Industry != "" && strings.EqualFold(mentors[i].Industry, criteria.Industry) {
			score += 25
		}

		// 2. Experience Level Match (up to 15 points)
		if criteria.ExperienceLevel != "" && strings.EqualFold(mentors[i].ExperienceLevel, criteria.ExperienceLevel) {
			score += 15
		}

		// 3. Skills overlap (up to 25 points)
		if len(searchSkills) > 0 {
			mentorSkills := parseTokens(mentors[i].Skills)
			overlap := countOverlap(searchSkills, mentorSkills)
			if len(searchSkills) > 0 {
				skillRatio := float64(overlap) / float64(len(searchSkills))
				if skillRatio > 1.0 {
					skillRatio = 1.0
				}
				score += int(skillRatio * 25)
			}
		}

		// 4. Rating Bonus (up to 15 points: 5.0 -> 15 pts)
		if mentors[i].AverageRating > 0 {
			score += int((mentors[i].AverageRating / 5.0) * 15)
		}

		// 5. Timezone Overlap Bonus (up to 10 points)
		if criteria.Timezone != "" && mentors[i].Timezone != "" {
			if strings.EqualFold(mentors[i].Timezone, criteria.Timezone) {
				score += 10
			}
		}

		// 6. Language Match Bonus (up to 10 points)
		if criteria.Language != "" && mentors[i].Languages != "" {
			if strings.Contains(strings.ToLower(mentors[i].Languages), strings.ToLower(criteria.Language)) {
				score += 10
			}
		}

		// 7. Review Count Credibility (up to 5 points)
		if mentors[i].ReviewCount >= 10 {
			score += 5
		} else if mentors[i].ReviewCount >= 3 {
			score += 3
		} else if mentors[i].ReviewCount >= 1 {
			score += 1
		}

		// Baseline compatibility score when no search filters or reviews exist yet
		if score == 0 {
			base := 70
			if mentors[i].Bio != "" {
				base += 8
			}
			if mentors[i].Skills != "" {
				base += 8
			}
			if mentors[i].Industry != "" {
				base += 5
			}
			if mentors[i].HourlyRateCents > 0 {
				base += 4
			}
			score = base
		}

		mentors[i].MatchScore = score
	}

	// Sort mentors descending by match score, then average rating
	sort.Slice(mentors, func(i, j int) bool {
		if mentors[i].MatchScore != mentors[j].MatchScore {
			return mentors[i].MatchScore > mentors[j].MatchScore
		}
		return mentors[i].AverageRating > mentors[j].AverageRating
	})

	return mentors, nil
}

func (u *matchUsecase) GuidedGoalSearch(ctx context.Context, req domain.GuidedSearchRequest) ([]domain.Mentor, error) {
	criteria := domain.SearchCriteria{
		GoalText:           req.GoalDescription,
		Industry:           req.TargetIndustry,
		MaxHourlyRateCents: req.MaxBudgetHourly,
		Language:           req.Language,
		UseVector:          true,
	}
	return u.GetMatchingMentors(ctx, criteria)
}

func (u *matchUsecase) AddFavorite(ctx context.Context, menteeID, mentorID string) error {
	return u.repo.AddFavorite(ctx, menteeID, mentorID)
}

func (u *matchUsecase) RemoveFavorite(ctx context.Context, menteeID, mentorID string) error {
	return u.repo.RemoveFavorite(ctx, menteeID, mentorID)
}

func (u *matchUsecase) GetFavorites(ctx context.Context, menteeID string) ([]domain.Mentor, error) {
	return u.repo.GetFavorites(ctx, menteeID)
}

func (u *matchUsecase) GetMentorBadges(ctx context.Context, mentorID string) ([]domain.Badge, error) {
	return u.repo.GetMentorBadges(ctx, mentorID)
}

func (u *matchUsecase) AwardBadge(ctx context.Context, mentorID, badgeID, awardedBy string) error {
	return u.repo.AwardBadge(ctx, mentorID, badgeID, awardedBy)
}

func (u *matchUsecase) ListBadges(ctx context.Context) ([]domain.Badge, error) {
	return u.repo.ListAllBadges(ctx)
}

func (u *matchUsecase) GetRelationship(ctx context.Context, mentorID, menteeID string) (*domain.MentorRelationship, error) {
	return u.repo.GetRelationship(ctx, mentorID, menteeID)
}

func (u *matchUsecase) GetMentorCalendar(ctx context.Context, mentorID string) ([]domain.MentorCalendarSlot, error) {
	return u.repo.GetMentorCalendar(ctx, mentorID)
}

// Skill Trees

func (u *matchUsecase) CreateSkillTree(ctx context.Context, req *domain.CreateSkillTreeRequest) (*domain.SkillTreeDTO, error) {
	tree := &models.SkillTree{
		Title:       req.Title,
		Domain:      req.Domain,
		Description: req.Description,
	}
	nodes := make([]models.SkillNode, len(req.Nodes))
	for i, n := range req.Nodes {
		var parentID *string
		if n.ParentNodeID != "" {
			parentID = &n.ParentNodeID
		}
		nodes[i] = models.SkillNode{
			Title:        n.Title,
			Description:  n.Description,
			OrderIndex:   n.OrderIndex,
			ParentNodeID: parentID,
			RequiredXP:   n.RequiredXP,
			ResourceURL:  n.ResourceURL,
		}
	}

	if err := u.repo.CreateSkillTree(ctx, tree, nodes); err != nil {
		return nil, err
	}

	return u.GetSkillTree(ctx, "", tree.ID)
}

func (u *matchUsecase) ListSkillTrees(ctx context.Context, userID, domainFilter string) ([]domain.SkillTreeDTO, error) {
	trees, err := u.repo.ListSkillTrees(ctx, domainFilter)
	if err != nil {
		return nil, err
	}

	result := make([]domain.SkillTreeDTO, 0, len(trees))
	for _, t := range trees {
		dto, err := u.GetSkillTree(ctx, userID, t.ID)
		if err == nil && dto != nil {
			result = append(result, *dto)
		}
	}
	return result, nil
}

func (u *matchUsecase) GetSkillTree(ctx context.Context, userID, treeID string) (*domain.SkillTreeDTO, error) {
	tree, nodes, err := u.repo.GetSkillTree(ctx, treeID)
	if err != nil {
		return nil, err
	}

	userProgressMap := make(map[string]string)
	if userID != "" {
		progList, _ := u.repo.GetUserSkillProgress(ctx, userID, treeID)
		for _, p := range progList {
			userProgressMap[p.NodeID] = p.Status
		}
	}

	completedCount := 0
	nodeDTOs := make([]domain.SkillNodeDTO, len(nodes))
	for i, n := range nodes {
		status := "locked"
		if s, ok := userProgressMap[n.ID]; ok {
			status = s
		} else if n.ParentNodeID == nil || *n.ParentNodeID == "" || i == 0 {
			status = "in_progress" // root nodes open by default
		}

		if status == "completed" {
			completedCount++
		}

		var parentID string
		if n.ParentNodeID != nil {
			parentID = *n.ParentNodeID
		}

		nodeDTOs[i] = domain.SkillNodeDTO{
			ID:           n.ID,
			TreeID:       n.TreeID,
			Title:        n.Title,
			Description:  n.Description,
			OrderIndex:   n.OrderIndex,
			ParentNodeID: parentID,
			RequiredXP:   n.RequiredXP,
			ResourceURL:  n.ResourceURL,
			Status:       status,
		}
	}

	progressPct := 0
	if len(nodes) > 0 {
		progressPct = (completedCount * 100) / len(nodes)
	}

	return &domain.SkillTreeDTO{
		ID:             tree.ID,
		Title:          tree.Title,
		Domain:         tree.Domain,
		Description:    tree.Description,
		Nodes:          nodeDTOs,
		TotalNodes:     len(nodes),
		CompletedNodes: completedCount,
		ProgressPct:    progressPct,
	}, nil
}

func (u *matchUsecase) UpdateNodeProgress(ctx context.Context, userID, nodeID string, req *domain.UpdateNodeProgressRequest) error {
	status := req.Status
	if status == "" {
		status = "completed"
	}
	return u.repo.UpdateNodeProgress(ctx, userID, nodeID, status)
}

// Study Circles

func (u *matchUsecase) CreateStudyCircle(ctx context.Context, userID string, req *domain.CreateStudyCircleRequest) (*domain.StudyCircleDTO, error) {
	maxM := req.MaxMembers
	if maxM <= 0 {
		maxM = 50
	}
	circle := &models.StudyCircle{
		Name:        req.Name,
		Topic:       req.Topic,
		Description: req.Description,
		CreatorID:   userID,
		MaxMembers:  maxM,
		IsPrivate:   req.IsPrivate,
	}
	if err := u.repo.CreateStudyCircle(ctx, circle); err != nil {
		return nil, err
	}

	return &domain.StudyCircleDTO{
		ID:          circle.ID,
		Name:        circle.Name,
		Topic:       circle.Topic,
		Description: circle.Description,
		CreatorID:   circle.CreatorID,
		MaxMembers:  circle.MaxMembers,
		MemberCount: 1,
		IsPrivate:   circle.IsPrivate,
		Joined:      true,
		CreatedAt:   circle.CreatedAt,
	}, nil
}

func (u *matchUsecase) ListStudyCircles(ctx context.Context, userID, topic string) ([]domain.StudyCircleDTO, error) {
	circles, err := u.repo.ListStudyCircles(ctx, topic)
	if err != nil {
		return nil, err
	}

	result := make([]domain.StudyCircleDTO, len(circles))
	for i, c := range circles {
		mCount, _ := u.repo.GetCircleMemberCount(ctx, c.ID)
		isMember := false
		if userID != "" {
			isMember, _ = u.repo.IsCircleMember(ctx, c.ID, userID)
		}
		result[i] = domain.StudyCircleDTO{
			ID:          c.ID,
			Name:        c.Name,
			Topic:       c.Topic,
			Description: c.Description,
			CreatorID:   c.CreatorID,
			MaxMembers:  c.MaxMembers,
			MemberCount: mCount,
			IsPrivate:   c.IsPrivate,
			Joined:      isMember,
			CreatedAt:   c.CreatedAt,
		}
	}
	return result, nil
}

func (u *matchUsecase) JoinStudyCircle(ctx context.Context, userID, circleID string) error {
	member := &models.CircleMember{
		CircleID: circleID,
		UserID:   userID,
		Role:     "member",
	}
	return u.repo.JoinStudyCircle(ctx, member)
}

func (u *matchUsecase) LeaveStudyCircle(ctx context.Context, userID, circleID string) error {
	return u.repo.LeaveStudyCircle(ctx, circleID, userID)
}

func (u *matchUsecase) GetCircleMembers(ctx context.Context, circleID string) ([]domain.CircleMemberDTO, error) {
	members, err := u.repo.GetCircleMembers(ctx, circleID)
	if err != nil {
		return nil, err
	}
	result := make([]domain.CircleMemberDTO, len(members))
	for i, m := range members {
		result[i] = domain.CircleMemberDTO{
			CircleID: m.CircleID,
			UserID:   m.UserID,
			Role:     m.Role,
			JoinedAt: m.JoinedAt,
		}
	}
	return result, nil
}

func parseTokens(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '/'
	})
	var tokens []string
	for _, p := range parts {
		cleaned := strings.ToLower(strings.TrimSpace(p))
		if cleaned != "" {
			tokens = append(tokens, cleaned)
		}
	}
	return tokens
}

func countOverlap(a, b []string) int {
	bMap := make(map[string]bool)
	for _, item := range b {
		bMap[item] = true
	}
	count := 0
	for _, item := range a {
		if bMap[item] {
			count++
		}
	}
	return count
}

