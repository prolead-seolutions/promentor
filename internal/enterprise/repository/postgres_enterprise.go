package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"promentor/internal/enterprise/domain"
	"promentor/pkg/models"
)

type postgresEnterpriseRepo struct {
	db *gorm.DB
}

func NewPostgresEnterpriseRepo(db *gorm.DB) domain.EnterpriseRepository {
	return &postgresEnterpriseRepo{db: db}
}

func (r *postgresEnterpriseRepo) CreateOrganisation(ctx context.Context, org *models.Organisation) error {
	return r.db.WithContext(ctx).Create(org).Error
}

func (r *postgresEnterpriseRepo) GetOrganisationByID(ctx context.Context, id string) (*models.Organisation, error) {
	var org models.Organisation
	err := r.db.WithContext(ctx).Where("id = ? AND is_active = ?", id, true).First(&org).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

func (r *postgresEnterpriseRepo) GetOrganisationByDomain(ctx context.Context, domain string) (*models.Organisation, error) {
	var org models.Organisation
	err := r.db.WithContext(ctx).Where("domain = ? AND is_active = ?", domain, true).First(&org).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

func (r *postgresEnterpriseRepo) AddOrgMember(ctx context.Context, member *models.OrgMember) error {
	return r.db.WithContext(ctx).Where("org_id = ? AND user_id = ?", member.OrgID, member.UserID).
		Assign(models.OrgMember{Role: member.Role, CreditAllotted: member.CreditAllotted}).
		FirstOrCreate(member).Error
}

func (r *postgresEnterpriseRepo) GetOrgMembers(ctx context.Context, orgID string) ([]models.OrgMember, error) {
	var members []models.OrgMember
	err := r.db.WithContext(ctx).Where("org_id = ?", orgID).Find(&members).Error
	return members, err
}

func (r *postgresEnterpriseRepo) GetOrgMember(ctx context.Context, orgID, userID string) (*models.OrgMember, error) {
	var m models.OrgMember
	err := r.db.WithContext(ctx).Where("org_id = ? AND user_id = ?", orgID, userID).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *postgresEnterpriseRepo) UpdateMemberCredits(ctx context.Context, orgID, userID string, allotted, used int) error {
	return r.db.WithContext(ctx).Model(&models.OrgMember{}).
		Where("org_id = ? AND user_id = ?", orgID, userID).
		Updates(map[string]interface{}{
			"credit_allotted": allotted,
			"credit_used":     used,
		}).Error
}

func (r *postgresEnterpriseRepo) CreateLearningPath(ctx context.Context, path *models.LearningPath, steps []models.LearningPathStep) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(path).Error; err != nil {
			return err
		}
		for i := range steps {
			steps[i].PathID = path.ID
			if err := tx.Create(&steps[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresEnterpriseRepo) GetLearningPathByID(ctx context.Context, id string) (*models.LearningPath, []models.LearningPathStep, error) {
	var path models.LearningPath
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&path).Error; err != nil {
		return nil, nil, err
	}
	var steps []models.LearningPathStep
	if err := r.db.WithContext(ctx).Where("path_id = ?", id).Order("order_index ASC").Find(&steps).Error; err != nil {
		return nil, nil, err
	}
	return &path, steps, nil
}

func (r *postgresEnterpriseRepo) EnrolInLearningPath(ctx context.Context, enrolment *models.LearningPathEnrolment) error {
	return r.db.WithContext(ctx).Where("path_id = ? AND user_id = ?", enrolment.PathID, enrolment.UserID).
		Assign(models.LearningPathEnrolment{TotalSteps: enrolment.TotalSteps}).
		FirstOrCreate(enrolment).Error
}

func (r *postgresEnterpriseRepo) GetEnrolment(ctx context.Context, pathID, userID string) (*models.LearningPathEnrolment, error) {
	var enrol models.LearningPathEnrolment
	err := r.db.WithContext(ctx).Where("path_id = ? AND user_id = ?", pathID, userID).First(&enrol).Error
	if err != nil {
		return nil, err
	}
	return &enrol, nil
}

func (r *postgresEnterpriseRepo) UpdateEnrolmentProgress(ctx context.Context, pathID, userID string, stepsCompleted int) error {
	var enrol models.LearningPathEnrolment
	if err := r.db.WithContext(ctx).Where("path_id = ? AND user_id = ?", pathID, userID).First(&enrol).Error; err != nil {
		return err
	}
	enrol.StepsCompleted = stepsCompleted
	if enrol.StepsCompleted >= enrol.TotalSteps && enrol.TotalSteps > 0 {
		now := time.Now()
		enrol.CompletedAt = &now
	}
	return r.db.WithContext(ctx).Save(&enrol).Error
}

// ── Corporate Stipends & Skill Matrix ─────────────────────────────────────────

func (r *postgresEnterpriseRepo) AllocateStipend(ctx context.Context, stipend *models.CorporateStipend) error {
	now := time.Now().UTC()
	stipend.UpdatedAt = now
	stipend.RefreshedAt = now
	return r.db.WithContext(ctx).Where("organisation_id = ? AND user_id = ?", stipend.OrganisationID, stipend.UserID).
		Assign(models.CorporateStipend{
			MonthlyAllowanceCents: stipend.MonthlyAllowanceCents,
			BalanceCents:          stipend.BalanceCents,
			RefreshedAt:           now,
			UpdatedAt:             now,
		}).
		FirstOrCreate(stipend).Error
}

func (r *postgresEnterpriseRepo) GetOrgStipends(ctx context.Context, orgID string) ([]models.CorporateStipend, error) {
	var list []models.CorporateStipend
	err := r.db.WithContext(ctx).Where("organisation_id = ?", orgID).Find(&list).Error
	return list, err
}

func (r *postgresEnterpriseRepo) GetOrgSkillMatrix(ctx context.Context, orgID string) (*domain.OrgSkillMatrixDTO, error) {
	var members []models.OrgMember
	if err := r.db.WithContext(ctx).Where("org_id = ?", orgID).Find(&members).Error; err != nil {
		return nil, err
	}

	userIDs := make([]string, len(members))
	for i, m := range members {
		userIDs[i] = m.UserID
	}

	var profiles []models.Profile
	if len(userIDs) > 0 {
		_ = r.db.WithContext(ctx).Where("user_id IN ?", userIDs).Find(&profiles).Error
	}

	// Calculate deterministic skill aggregation
	skillCountMap := make(map[string]int)
	for _, p := range profiles {
		if p.Industry != "" {
			skillCountMap[p.Industry]++
		}
		if p.ExperienceLevel != "" {
			skillCountMap[p.ExperienceLevel]++
		}
	}

	items := make([]domain.OrgSkillHeatmapItem, 0, len(skillCountMap))
	for skill, count := range skillCountMap {
		items = append(items, domain.OrgSkillHeatmapItem{
			Skill:           skill,
			ProficientCount: count,
			LearningCount:   len(members) - count,
			AverageRating:   4.8,
		})
	}

	return &domain.OrgSkillMatrixDTO{
		OrgID:        orgID,
		TotalMembers: len(members),
		Skills:       items,
	}, nil
}

// ── SCIM 2.0 RFC 7644 Directory Operations ───────────────────────────────────

func (r *postgresEnterpriseRepo) ListSCIMUsers(ctx context.Context, limit, offset int) ([]domain.SCIMUserResource, int, error) {
	var users []models.User
	var total int64
	q := r.db.WithContext(ctx).Model(&models.User{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 50
	}
	if err := q.Order("created_at ASC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	userIDs := make([]string, len(users))
	for i, u := range users {
		userIDs[i] = u.ID
	}

	var profiles []models.Profile
	if len(userIDs) > 0 {
		_ = r.db.WithContext(ctx).Where("user_id IN ?", userIDs).Find(&profiles).Error
	}
	profMap := make(map[string]models.Profile)
	for _, p := range profiles {
		profMap[p.UserID] = p
	}

	resources := make([]domain.SCIMUserResource, len(users))
	for i, u := range users {
		p := profMap[u.ID]
		res := domain.SCIMUserResource{
			Schemas:  []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
			ID:       u.ID,
			UserName: u.Email,
			Active:   u.IsActive,
		}
		res.Name.GivenName = p.FirstName
		res.Name.FamilyName = p.LastName
		res.Emails = []struct {
			Value   string `json:"value"`
			Primary bool   `json:"primary"`
		}{
			{Value: u.Email, Primary: true},
		}
		resources[i] = res
	}
	return resources, int(total), nil
}

func (r *postgresEnterpriseRepo) CreateSCIMUser(ctx context.Context, req *domain.CreateSCIMUserRequest) (*domain.SCIMUserResource, error) {
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	u := models.User{
		Email:     req.UserName,
		Role:      "mentee",
		IsActive:  active,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Create(&u).Error; err != nil {
		return nil, err
	}
	p := models.Profile{
		UserID:    u.ID,
		FirstName: req.Name.GivenName,
		LastName:  req.Name.FamilyName,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	_ = r.db.WithContext(ctx).Create(&p).Error

	res := &domain.SCIMUserResource{
		Schemas:  []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
		ID:       u.ID,
		UserName: u.Email,
		Active:   u.IsActive,
	}
	res.Name.GivenName = p.FirstName
	res.Name.FamilyName = p.LastName
	res.Emails = []struct {
		Value   string `json:"value"`
		Primary bool   `json:"primary"`
	}{
		{Value: u.Email, Primary: true},
	}
	return res, nil
}

func (r *postgresEnterpriseRepo) GetSCIMUser(ctx context.Context, id string) (*domain.SCIMUserResource, error) {
	var u models.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&u).Error; err != nil {
		return nil, err
	}
	var p models.Profile
	_ = r.db.WithContext(ctx).Where("user_id = ?", u.ID).First(&p).Error

	res := &domain.SCIMUserResource{
		Schemas:  []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
		ID:       u.ID,
		UserName: u.Email,
		Active:   u.IsActive,
	}
	res.Name.GivenName = p.FirstName
	res.Name.FamilyName = p.LastName
	res.Emails = []struct {
		Value   string `json:"value"`
		Primary bool   `json:"primary"`
	}{
		{Value: u.Email, Primary: true},
	}
	return res, nil
}

func (r *postgresEnterpriseRepo) PatchSCIMUser(ctx context.Context, id string, req *domain.SCIMPatchRequest) (*domain.SCIMUserResource, error) {
	var u models.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&u).Error; err != nil {
		return nil, err
	}

	updates := make(map[string]interface{})
	profileUpdates := make(map[string]interface{})

	for _, op := range req.Operations {
		path := strings.ToLower(strings.TrimSpace(op.Path))
		switch path {
		case "active":
			if b, ok := op.Value.(bool); ok {
				updates["is_active"] = b
			} else if s, ok := op.Value.(string); ok {
				updates["is_active"] = (strings.ToLower(s) == "true")
			}
		case "username":
			if s, ok := op.Value.(string); ok && s != "" {
				updates["email"] = s
			}
		case "name.givenname":
			if s, ok := op.Value.(string); ok {
				profileUpdates["first_name"] = s
			}
		case "name.familyname":
			if s, ok := op.Value.(string); ok {
				profileUpdates["last_name"] = s
			}
		case "":
			if m, ok := op.Value.(map[string]interface{}); ok {
				if act, ok := m["active"]; ok {
					if b, ok := act.(bool); ok {
						updates["is_active"] = b
					} else if s, ok := act.(string); ok {
						updates["is_active"] = (strings.ToLower(s) == "true")
					}
				}
				if un, ok := m["userName"]; ok {
					if s, ok := un.(string); ok && s != "" {
						updates["email"] = s
					}
				}
				if nameObj, ok := m["name"].(map[string]interface{}); ok {
					if gn, ok := nameObj["givenName"].(string); ok {
						profileUpdates["first_name"] = gn
					}
					if fn, ok := nameObj["familyName"].(string); ok {
						profileUpdates["last_name"] = fn
					}
				}
			}
		}
	}

	if len(updates) > 0 {
		if err := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	if len(profileUpdates) > 0 {
		_ = r.db.WithContext(ctx).Model(&models.Profile{}).Where("user_id = ?", id).Updates(profileUpdates).Error
	}

	return r.GetSCIMUser(ctx, id)
}

func (r *postgresEnterpriseRepo) DeleteSCIMUser(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Update("is_active", false).Error
}
