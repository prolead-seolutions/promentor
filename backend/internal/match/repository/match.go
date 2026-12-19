package repository

import (
	"context"
	"errors"
	"time"

	"promentor/internal/match/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type postgresMatchRepository struct {
	db *gorm.DB
}

func NewPostgresMatchRepository(db *gorm.DB) domain.MatchRepository {
	return &postgresMatchRepository{db: db}
}

func (r *postgresMatchRepository) SearchMentors(ctx context.Context, criteria domain.SearchCriteria) ([]domain.Mentor, error) {
	// Apply pagination defaults.
	limit := criteria.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := criteria.Offset
	if offset < 0 {
		offset = 0
	}

	// Build the query with an optional LEFT JOIN for favorites when a menteeID is provided.
	// This eliminates the separate favorites round-trip (Fix #3).
	type profileRow struct {
		ID              string
		UserID          string
		FirstName       string
		LastName        string
		Bio             string
		AvatarURL       string
		Industry        string
		ExperienceLevel string
		Skills          string
		HourlyRateCents int64
		Timezone        string
		Languages       string
		AverageRating     float64
		ReviewCount       int
		PurpleBadgeStatus    string
		PurpleBadgeExpiresAt *time.Time
		FavMentorID          *string // NULL when not a favorite
	}

	q := r.db.WithContext(ctx).
		Table("profiles").
		Joins("JOIN users ON users.id = profiles.user_id").
		Where("users.role = ? AND users.is_active = true AND profiles.is_mentor_approved = true", "mentor")

	selectCols := `profiles.id, profiles.user_id, profiles.first_name, profiles.last_name,
			profiles.bio, profiles.avatar_url, profiles.industry, profiles.experience_level,
			profiles.skills, profiles.hourly_rate_cents, profiles.timezone, profiles.languages,
			profiles.average_rating, profiles.review_count, profiles.purple_badge_status, profiles.purple_badge_expires_at`

	if criteria.MenteeID != "" {
		q = q.Select(selectCols + `, fav.mentor_id AS fav_mentor_id`).
			Joins("LEFT JOIN favorite_mentors fav ON fav.mentor_id = profiles.user_id AND fav.mentee_id = ?", criteria.MenteeID)
	} else {
		q = q.Select(selectCols + `, CAST(NULL AS text) AS fav_mentor_id`)
	}

	if criteria.Industry != "" {
		q = q.Where("profiles.industry ILIKE ?", "%"+criteria.Industry+"%")
	}
	if criteria.ExperienceLevel != "" {
		q = q.Where("profiles.experience_level = ?", criteria.ExperienceLevel)
	}
	if criteria.MinRating > 0 {
		q = q.Where("profiles.average_rating >= ?", criteria.MinRating)
	}
	if criteria.MaxHourlyRateCents > 0 {
		q = q.Where("profiles.hourly_rate_cents <= ?", criteria.MaxHourlyRateCents)
	}
	if criteria.Language != "" {
		q = q.Where("profiles.languages ILIKE ?", "%"+criteria.Language+"%")
	}
	if criteria.Query != "" && !criteria.UseVector {
		searchPattern := "%" + criteria.Query + "%"
		q = q.Where("profiles.first_name ILIKE ? OR profiles.last_name ILIKE ? OR profiles.bio ILIKE ? OR profiles.skills ILIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern)
	}

	var rows []profileRow
	if err := q.Limit(limit).Offset(offset).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []domain.Mentor{}, nil
	}

	// Batch-load badges for all matched mentors in a single query.
	mentorIDs := make([]string, len(rows))
	for i, p := range rows {
		mentorIDs[i] = p.UserID
	}

	badgeMap := make(map[string][]domain.Badge)
	if len(mentorIDs) > 0 {
		type BadgeResult struct {
			MentorID    string
			BadgeID     string
			Name        string
			Description string
			Icon        string
			AwardedAt   time.Time
		}
		var bResults []BadgeResult
		r.db.WithContext(ctx).Table("mentor_badges").
			Select("mentor_badges.mentor_id, mentor_badges.badge_id, badges.name, badges.description, badges.icon, mentor_badges.awarded_at").
			Joins("JOIN badges ON badges.id = mentor_badges.badge_id").
			Where("mentor_badges.mentor_id IN ?", mentorIDs).
			Scan(&bResults)

		for _, b := range bResults {
			awarded := b.AwardedAt
			badgeMap[b.MentorID] = append(badgeMap[b.MentorID], domain.Badge{
				ID:          b.BadgeID,
				Name:        b.Name,
				Description: b.Description,
				Icon:        b.Icon,
				AwardedAt:   &awarded,
			})
		}
	}

	mentors := make([]domain.Mentor, 0, len(rows))
	for _, p := range rows {
		mentors = append(mentors, domain.Mentor{
			ID:              p.ID,
			UserID:          p.UserID,
			FirstName:       p.FirstName,
			LastName:        p.LastName,
			Bio:             p.Bio,
			AvatarURL:       p.AvatarURL,
			Industry:        p.Industry,
			ExperienceLevel: p.ExperienceLevel,
			Skills:          p.Skills,
			HourlyRateCents: p.HourlyRateCents,
			Timezone:        p.Timezone,
			Languages:       p.Languages,
			AverageRating:     p.AverageRating,
			ReviewCount:       p.ReviewCount,
			IsFavorite:        p.FavMentorID != nil,
			PurpleBadgeActive: p.PurpleBadgeStatus == "active" && (p.PurpleBadgeExpiresAt == nil || p.PurpleBadgeExpiresAt.After(time.Now().UTC())),
			Badges:            badgeMap[p.UserID],
		})
	}
	return mentors, nil
}


func (r *postgresMatchRepository) AddFavorite(ctx context.Context, menteeID, mentorID string) error {
	fav := &models.FavoriteMentor{
		MenteeID:  menteeID,
		MentorID:  mentorID,
		CreatedAt: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).
		Where(models.FavoriteMentor{MenteeID: menteeID, MentorID: mentorID}).
		FirstOrCreate(fav).Error
}

func (r *postgresMatchRepository) RemoveFavorite(ctx context.Context, menteeID, mentorID string) error {
	return r.db.WithContext(ctx).
		Where("mentee_id = ? AND mentor_id = ?", menteeID, mentorID).
		Delete(&models.FavoriteMentor{}).Error
}

func (r *postgresMatchRepository) GetFavorites(ctx context.Context, menteeID string) ([]domain.Mentor, error) {
	var profiles []models.Profile
	err := r.db.WithContext(ctx).
		Joins("JOIN favorite_mentors ON favorite_mentors.mentor_id = profiles.user_id").
		Where("favorite_mentors.mentee_id = ?", menteeID).
		Find(&profiles).Error
	if err != nil {
		return nil, err
	}

	mentors := make([]domain.Mentor, 0, len(profiles))
	for _, p := range profiles {
		mentors = append(mentors, domain.Mentor{
			ID:              p.ID,
			UserID:          p.UserID,
			FirstName:       p.FirstName,
			LastName:        p.LastName,
			Bio:             p.Bio,
			AvatarURL:       p.AvatarURL,
			Industry:        p.Industry,
			ExperienceLevel: p.ExperienceLevel,
			Skills:          p.Skills,
			HourlyRateCents: p.HourlyRateCents,
			Timezone:        p.Timezone,
			Languages:       p.Languages,
			AverageRating:   p.AverageRating,
			ReviewCount:     p.ReviewCount,
			IsFavorite:      true,
		})
	}
	return mentors, nil
}

func (r *postgresMatchRepository) IsFavorite(ctx context.Context, menteeID, mentorID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.FavoriteMentor{}).
		Where("mentee_id = ? AND mentor_id = ?", menteeID, mentorID).
		Count(&count).Error
	return count > 0, err
}

func (r *postgresMatchRepository) GetMentorBadges(ctx context.Context, mentorID string) ([]domain.Badge, error) {
	type BadgeRow struct {
		BadgeID     string
		Name        string
		Description string
		Icon        string
		AwardedAt   time.Time
	}
	var rows []BadgeRow
	err := r.db.WithContext(ctx).Table("mentor_badges").
		Select("mentor_badges.badge_id, badges.name, badges.description, badges.icon, mentor_badges.awarded_at").
		Joins("JOIN badges ON badges.id = mentor_badges.badge_id").
		Where("mentor_badges.mentor_id = ?", mentorID).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	badges := make([]domain.Badge, len(rows))
	for i, b := range rows {
		awarded := b.AwardedAt
		badges[i] = domain.Badge{
			ID:          b.BadgeID,
			Name:        b.Name,
			Description: b.Description,
			Icon:        b.Icon,
			AwardedAt:   &awarded,
		}
	}
	return badges, nil
}

func (r *postgresMatchRepository) AwardBadge(ctx context.Context, mentorID, badgeID, awardedBy string) error {
	mb := &models.MentorBadge{
		MentorID:  mentorID,
		BadgeID:   badgeID,
		AwardedBy: awardedBy,
		AwardedAt: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).
		Where(models.MentorBadge{MentorID: mentorID, BadgeID: badgeID}).
		FirstOrCreate(mb).Error
}

func (r *postgresMatchRepository) ListAllBadges(ctx context.Context) ([]domain.Badge, error) {
	var badges []models.Badge
	if err := r.db.WithContext(ctx).Find(&badges).Error; err != nil {
		return nil, err
	}
	res := make([]domain.Badge, len(badges))
	for i, b := range badges {
		res[i] = domain.Badge{
			ID:          b.ID,
			Name:        b.Name,
			Description: b.Description,
			Icon:        b.Icon,
		}
	}
	return res, nil
}

func (r *postgresMatchRepository) GetRelationship(ctx context.Context, mentorID, menteeID string) (*domain.MentorRelationship, error) {
	var rel models.MentorRelationship
	err := r.db.WithContext(ctx).
		Where("mentor_id = ? AND mentee_id = ?", mentorID, menteeID).
		First(&rel).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return &domain.MentorRelationship{
				MentorID:        mentorID,
				MenteeID:        menteeID,
				TotalSessions:   0,
				TotalSpendCents: 0,
			}, nil
		}
		return nil, err
	}
	return &domain.MentorRelationship{
		MentorID:        rel.MentorID,
		MenteeID:        rel.MenteeID,
		TotalSessions:   rel.TotalSessions,
		TotalSpendCents: rel.TotalSpendCents,
		FirstSessionAt:  rel.FirstSessionAt,
		LastSessionAt:   rel.LastSessionAt,
	}, nil
}

func (r *postgresMatchRepository) UpdateRelationship(ctx context.Context, mentorID, menteeID string, spendDelta int64) error {
	now := time.Now().UTC()
	// Fix #11: single atomic upsert eliminates the read-then-write race and extra round-trip.
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO mentor_relationships
			(id, mentor_id, mentee_id, total_sessions, total_spend_cents, first_session_at, last_session_at, created_at, updated_at)
		VALUES
			(gen_random_uuid(), ?, ?, 1, ?, ?, ?, ?, ?)
		ON CONFLICT (mentor_id, mentee_id) DO UPDATE SET
			total_sessions    = mentor_relationships.total_sessions + 1,
			total_spend_cents = mentor_relationships.total_spend_cents + EXCLUDED.total_spend_cents,
			last_session_at   = EXCLUDED.last_session_at,
			updated_at        = EXCLUDED.updated_at
	`, mentorID, menteeID, spendDelta, now, now, now, now).Error
}


func (r *postgresMatchRepository) GetMentorCalendar(ctx context.Context, mentorID string) ([]domain.MentorCalendarSlot, error) {
	var avails []models.Availability
	if err := r.db.WithContext(ctx).Where("mentor_id = ?", mentorID).Find(&avails).Error; err != nil {
		return nil, err
	}

	days := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	slots := make([]domain.MentorCalendarSlot, 0, len(avails))
	for _, a := range avails {
		dayName := "Unknown"
		if a.DayOfWeek >= 0 && a.DayOfWeek < len(days) {
			dayName = days[a.DayOfWeek]
		}
		slots = append(slots, domain.MentorCalendarSlot{
			DayOfWeek: a.DayOfWeek,
			DayName:   dayName,
			StartTime: a.StartTime,
			EndTime:   a.EndTime,
			IsBooked:  false,
		})
	}
	return slots, nil
}

// Skill Trees

func (r *postgresMatchRepository) CreateSkillTree(ctx context.Context, tree *models.SkillTree, nodes []models.SkillNode) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(tree).Error; err != nil {
			return err
		}
		for i := range nodes {
			nodes[i].TreeID = tree.ID
			if err := tx.Create(&nodes[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresMatchRepository) ListSkillTrees(ctx context.Context, domainFilter string) ([]models.SkillTree, error) {
	var trees []models.SkillTree
	q := r.db.WithContext(ctx).Preload("Nodes")
	if domainFilter != "" {
		q = q.Where("domain ILIKE ?", "%"+domainFilter+"%")
	}
	if err := q.Find(&trees).Error; err != nil {
		return nil, err
	}
	return trees, nil
}

func (r *postgresMatchRepository) GetSkillTree(ctx context.Context, treeID string) (*models.SkillTree, []models.SkillNode, error) {
	var tree models.SkillTree
	if err := r.db.WithContext(ctx).Where("id = ?", treeID).First(&tree).Error; err != nil {
		return nil, nil, err
	}
	var nodes []models.SkillNode
	if err := r.db.WithContext(ctx).Where("tree_id = ?", treeID).Order("order_index ASC").Find(&nodes).Error; err != nil {
		return nil, nil, err
	}
	return &tree, nodes, nil
}

func (r *postgresMatchRepository) GetUserSkillProgress(ctx context.Context, userID, treeID string) ([]models.UserSkillProgress, error) {
	var progress []models.UserSkillProgress
	err := r.db.WithContext(ctx).
		Joins("JOIN skill_nodes ON skill_nodes.id = user_skill_progresses.node_id").
		Where("user_skill_progresses.user_id = ? AND skill_nodes.tree_id = ?", userID, treeID).
		Find(&progress).Error
	if err != nil {
		return nil, err
	}
	return progress, nil
}

func (r *postgresMatchRepository) UpdateNodeProgress(ctx context.Context, userID, nodeID, status string) error {
	var progress models.UserSkillProgress
	err := r.db.WithContext(ctx).Where("user_id = ? AND node_id = ?", userID, nodeID).First(&progress).Error
	now := time.Now().UTC()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			newProg := models.UserSkillProgress{
				UserID: userID,
				NodeID: nodeID,
				Status: status,
			}
			if status == "completed" {
				newProg.CompletedAt = &now
			}
			return r.db.WithContext(ctx).Create(&newProg).Error
		}
		return err
	}

	progress.Status = status
	if status == "completed" {
		progress.CompletedAt = &now
	}
	return r.db.WithContext(ctx).Save(&progress).Error
}

// Study Circles

func (r *postgresMatchRepository) CreateStudyCircle(ctx context.Context, circle *models.StudyCircle) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(circle).Error; err != nil {
			return err
		}
		// Creator is automatically owner/admin member
		ownerMember := models.CircleMember{
			CircleID: circle.ID,
			UserID:   circle.CreatorID,
			Role:     "lead",
			JoinedAt: time.Now().UTC(),
		}
		return tx.Create(&ownerMember).Error
	})
}

func (r *postgresMatchRepository) ListStudyCircles(ctx context.Context, topic string) ([]models.StudyCircle, error) {
	var circles []models.StudyCircle
	q := r.db.WithContext(ctx)
	if topic != "" {
		q = q.Where("topic ILIKE ?", "%"+topic+"%")
	}
	if err := q.Order("created_at DESC").Find(&circles).Error; err != nil {
		return nil, err
	}
	return circles, nil
}

func (r *postgresMatchRepository) GetStudyCircleByID(ctx context.Context, id string) (*models.StudyCircle, error) {
	var circle models.StudyCircle
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&circle).Error; err != nil {
		return nil, err
	}
	return &circle, nil
}

func (r *postgresMatchRepository) JoinStudyCircle(ctx context.Context, member *models.CircleMember) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var circle models.StudyCircle
		if err := tx.Where("id = ?", member.CircleID).First(&circle).Error; err != nil {
			return err
		}

		if circle.IsPrivate {
			return errors.New("cannot join a private study circle without an invitation")
		}

		if circle.MaxMembers > 0 {
			var count int64
			if err := tx.Model(&models.CircleMember{}).Where("circle_id = ?", member.CircleID).Count(&count).Error; err != nil {
				return err
			}
			if int(count) >= circle.MaxMembers {
				return errors.New("study circle has reached maximum member capacity")
			}
		}

		return tx.Where(models.CircleMember{CircleID: member.CircleID, UserID: member.UserID}).
			FirstOrCreate(member).Error
	})
}

func (r *postgresMatchRepository) LeaveStudyCircle(ctx context.Context, circleID, userID string) error {
	return r.db.WithContext(ctx).
		Where("circle_id = ? AND user_id = ?", circleID, userID).
		Delete(&models.CircleMember{}).Error
}

func (r *postgresMatchRepository) GetCircleMembers(ctx context.Context, circleID string) ([]models.CircleMember, error) {
	var members []models.CircleMember
	if err := r.db.WithContext(ctx).Where("circle_id = ?", circleID).Order("joined_at ASC").Find(&members).Error; err != nil {
		return nil, err
	}
	return members, nil
}

func (r *postgresMatchRepository) IsCircleMember(ctx context.Context, circleID, userID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.CircleMember{}).
		Where("circle_id = ? AND user_id = ?", circleID, userID).
		Count(&count).Error
	return count > 0, err
}

func (r *postgresMatchRepository) GetCircleMemberCount(ctx context.Context, circleID string) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.CircleMember{}).
		Where("circle_id = ?", circleID).
		Count(&count).Error
	return int(count), err
}

