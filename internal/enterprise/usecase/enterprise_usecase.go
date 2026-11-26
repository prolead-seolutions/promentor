package usecase

import (
	"context"
	"errors"

	"promentor/internal/enterprise/domain"
	"promentor/pkg/models"
)

type enterpriseUsecase struct {
	repo domain.EnterpriseRepository
}

func NewEnterpriseUsecase(repo domain.EnterpriseRepository) domain.EnterpriseUsecase {
	return &enterpriseUsecase{repo: repo}
}

func (u *enterpriseUsecase) CreateOrganisation(ctx context.Context, ownerID string, input domain.CreateOrgInput) (*models.Organisation, error) {
	if input.Name == "" {
		return nil, errors.New("organisation name is required")
	}
	if input.BillingEmail == "" {
		return nil, errors.New("billing_email is required")
	}
	if input.SeatCount <= 0 {
		input.SeatCount = 10
	}

	org := &models.Organisation{
		OwnerID:      ownerID,
		Name:         input.Name,
		BillingEmail: input.BillingEmail,
		SeatCount:    input.SeatCount,
		Domain:       input.Domain,
		IsActive:     true,
	}

	if err := u.repo.CreateOrganisation(ctx, org); err != nil {
		return nil, err
	}

	// Add owner as org member with role "owner"
	ownerMember := &models.OrgMember{
		OrgID:  org.ID,
		UserID: ownerID,
		Role:   "owner",
	}
	_ = u.repo.AddOrgMember(ctx, ownerMember)

	return org, nil
}

func (u *enterpriseUsecase) GetOrganisation(ctx context.Context, id string) (*models.Organisation, error) {
	return u.repo.GetOrganisationByID(ctx, id)
}

func (u *enterpriseUsecase) AddMember(ctx context.Context, requesterID, orgID string, input domain.AddMemberInput) (*models.OrgMember, error) {
	if input.UserID == "" {
		return nil, errors.New("user_id is required")
	}
	reqMember, err := u.repo.GetOrgMember(ctx, orgID, requesterID)
	if err != nil || (reqMember.Role != "owner" && reqMember.Role != "admin") {
		return nil, errors.New("permission denied: only owner or admin can add members")
	}

	if input.Role == "" {
		input.Role = "member"
	}

	member := &models.OrgMember{
		OrgID:          orgID,
		UserID:         input.UserID,
		Role:           input.Role,
		CreditAllotted: input.CreditAllotted,
	}

	if err := u.repo.AddOrgMember(ctx, member); err != nil {
		return nil, err
	}
	return member, nil
}

func (u *enterpriseUsecase) GetMembers(ctx context.Context, requesterID, orgID string) ([]models.OrgMember, error) {
	_, err := u.repo.GetOrgMember(ctx, orgID, requesterID)
	if err != nil {
		return nil, errors.New("access denied: you are not a member of this organisation")
	}
	return u.repo.GetOrgMembers(ctx, orgID)
}

func (u *enterpriseUsecase) GetOrgDashboard(ctx context.Context, requesterID, orgID string) (*domain.OrgDashboard, error) {
	org, err := u.repo.GetOrganisationByID(ctx, orgID)
	if err != nil {
		return nil, err
	}
	members, err := u.repo.GetOrgMembers(ctx, orgID)
	if err != nil {
		return nil, err
	}

	totalCredits := 0
	usedCredits := 0
	for _, m := range members {
		totalCredits += m.CreditAllotted
		usedCredits += m.CreditUsed
	}

	return &domain.OrgDashboard{
		Organisation: org,
		MemberCount:  len(members),
		TotalCredits: totalCredits,
		UsedCredits:  usedCredits,
		ActivePaths:  1,
	}, nil
}

func (u *enterpriseUsecase) CreateLearningPath(ctx context.Context, creatorID string, input domain.CreateLearningPathInput) (*models.LearningPath, error) {
	if input.Title == "" {
		return nil, errors.New("title is required")
	}

	path := &models.LearningPath{
		OrgID:       input.OrgID,
		CreatedBy:   creatorID,
		Title:       input.Title,
		Description: input.Description,
		IsPublic:    input.IsPublic,
	}

	steps := make([]models.LearningPathStep, len(input.Steps))
	for i, s := range input.Steps {
		steps[i] = models.LearningPathStep{
			StepType:   s.StepType,
			RefID:      s.RefID,
			Title:      s.Title,
			OrderIndex: s.OrderIndex,
		}
	}

	if err := u.repo.CreateLearningPath(ctx, path, steps); err != nil {
		return nil, err
	}
	return path, nil
}

func (u *enterpriseUsecase) GetLearningPath(ctx context.Context, id string) (*models.LearningPath, []models.LearningPathStep, error) {
	return u.repo.GetLearningPathByID(ctx, id)
}

func (u *enterpriseUsecase) EnrolInLearningPath(ctx context.Context, userID, pathID string) (*models.LearningPathEnrolment, error) {
	_, steps, err := u.repo.GetLearningPathByID(ctx, pathID)
	if err != nil {
		return nil, err
	}

	enrol := &models.LearningPathEnrolment{
		PathID:         pathID,
		UserID:         userID,
		TotalSteps:     len(steps),
		StepsCompleted: 0,
	}

	if err := u.repo.EnrolInLearningPath(ctx, enrol); err != nil {
		return nil, err
	}
	return enrol, nil
}

func (u *enterpriseUsecase) GetProgress(ctx context.Context, userID, pathID string) (*models.LearningPathEnrolment, error) {
	return u.repo.GetEnrolment(ctx, pathID, userID)
}

func (u *enterpriseUsecase) AdvanceProgress(ctx context.Context, userID, pathID string) (*models.LearningPathEnrolment, error) {
	enrol, err := u.repo.GetEnrolment(ctx, pathID, userID)
	if err != nil {
		return nil, err
	}

	if enrol.StepsCompleted < enrol.TotalSteps {
		enrol.StepsCompleted++
	}
	if err := u.repo.UpdateEnrolmentProgress(ctx, pathID, userID, enrol.StepsCompleted); err != nil {
		return nil, err
	}
	return enrol, nil
}

// ── Corporate Stipends & Skill Matrix ─────────────────────────────────────────

func (u *enterpriseUsecase) AllocateStipend(ctx context.Context, requesterID, orgID string, input domain.AllocateStipendInput) (*models.CorporateStipend, error) {
	mem, err := u.repo.GetOrgMember(ctx, orgID, requesterID)
	if err != nil || mem.Role != "admin" {
		return nil, errors.New("access denied: only organisation admins can allocate stipends")
	}

	stipend := &models.CorporateStipend{
		OrganisationID:        orgID,
		UserID:                input.UserID,
		MonthlyAllowanceCents: input.MonthlyAllowanceCents,
		BalanceCents:          input.MonthlyAllowanceCents,
	}

	if err := u.repo.AllocateStipend(ctx, stipend); err != nil {
		return nil, err
	}
	return stipend, nil
}

func (u *enterpriseUsecase) GetOrgStipends(ctx context.Context, requesterID, orgID string) ([]models.CorporateStipend, error) {
	mem, err := u.repo.GetOrgMember(ctx, orgID, requesterID)
	if err != nil || mem.Role != "admin" {
		return nil, errors.New("access denied: only organisation admins can view all stipends")
	}
	return u.repo.GetOrgStipends(ctx, orgID)
}

func (u *enterpriseUsecase) GetOrgSkillMatrix(ctx context.Context, requesterID, orgID string) (*domain.OrgSkillMatrixDTO, error) {
	_, err := u.repo.GetOrgMember(ctx, orgID, requesterID)
	if err != nil {
		return nil, errors.New("access denied: you are not a member of this organisation")
	}
	return u.repo.GetOrgSkillMatrix(ctx, orgID)
}

// ── SCIM 2.0 Directory Operations ─────────────────────────────────────────────

func (u *enterpriseUsecase) ListSCIMUsers(ctx context.Context, limit, offset int) (*domain.SCIMListResponse, error) {
	resources, total, err := u.repo.ListSCIMUsers(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	return &domain.SCIMListResponse{
		Schemas:      []string{"urn:ietf:params:scim:api:messages:2.0:ListResponse"},
		TotalResults: total,
		StartIndex:   offset + 1,
		ItemsPerPage: len(resources),
		Resources:    resources,
	}, nil
}

func (u *enterpriseUsecase) CreateSCIMUser(ctx context.Context, req *domain.CreateSCIMUserRequest) (*domain.SCIMUserResource, error) {
	if req.UserName == "" {
		return nil, errors.New("userName is required")
	}
	return u.repo.CreateSCIMUser(ctx, req)
}

func (u *enterpriseUsecase) GetSCIMUser(ctx context.Context, id string) (*domain.SCIMUserResource, error) {
	return u.repo.GetSCIMUser(ctx, id)
}

func (u *enterpriseUsecase) PatchSCIMUser(ctx context.Context, id string, req *domain.SCIMPatchRequest) (*domain.SCIMUserResource, error) {
	if id == "" {
		return nil, errors.New("user id is required")
	}
	return u.repo.PatchSCIMUser(ctx, id, req)
}

func (u *enterpriseUsecase) DeleteSCIMUser(ctx context.Context, id string) error {
	return u.repo.DeleteSCIMUser(ctx, id)
}

func (u *enterpriseUsecase) GetSCIMServiceProviderConfig() *domain.SCIMServiceProviderConfig {
	cfg := &domain.SCIMServiceProviderConfig{
		Schemas:          []string{"urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"},
		DocumentationURI: "https://promentor.internal/docs/scim",
	}
	cfg.Patch.Supported = true
	cfg.Bulk.Supported = false
	cfg.Filter.Supported = true
	cfg.Filter.MaxResults = 100
	cfg.ChangePassword.Supported = false
	cfg.Sort.Supported = false
	cfg.Etag.Supported = false
	cfg.AuthenticationSchemes = []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		SpecURI     string `json:"specUri"`
		Type        string `json:"type"`
		Primary     bool   `json:"primary"`
	}{
		{
			Name:        "OAuth Bearer Token",
			Description: "Authentication scheme using the OAuth Bearer Standard",
			SpecURI:     "http://www.rfc-editor.org/info/rfc6750",
			Type:        "oauthbearertoken",
			Primary:     true,
		},
	}
	return cfg
}

func (u *enterpriseUsecase) GetSCIMSchemas() interface{} {
	return map[string]interface{}{
		"schemas":      []string{"urn:ietf:params:scim:api:messages:2.0:ListResponse"},
		"totalResults": 1,
		"Resources": []map[string]interface{}{
			{
				"id":          "urn:ietf:params:scim:schemas:core:2.0:User",
				"name":        "User",
				"description": "User Account Schema",
				"schema":      "urn:ietf:params:scim:schemas:core:2.0:User",
			},
		},
	}
}
