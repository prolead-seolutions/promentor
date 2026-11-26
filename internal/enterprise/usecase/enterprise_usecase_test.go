package usecase_test

import (
	"context"
	"errors"
	"testing"

	"promentor/internal/enterprise/domain"
	"promentor/internal/enterprise/usecase"
	"promentor/pkg/models"
)

type mockEnterpriseRepo struct {
	orgs       map[string]*models.Organisation
	members    map[string][]models.OrgMember
	paths      map[string]*models.LearningPath
	pathSteps  map[string][]models.LearningPathStep
	enrolments map[string]*models.LearningPathEnrolment
}

func newMockEnterpriseRepo() *mockEnterpriseRepo {
	return &mockEnterpriseRepo{
		orgs:       make(map[string]*models.Organisation),
		members:    make(map[string][]models.OrgMember),
		paths:      make(map[string]*models.LearningPath),
		pathSteps:  make(map[string][]models.LearningPathStep),
		enrolments: make(map[string]*models.LearningPathEnrolment),
	}
}

func (m *mockEnterpriseRepo) CreateOrganisation(ctx context.Context, org *models.Organisation) error {
	org.ID = "org-1"
	m.orgs[org.ID] = org
	return nil
}

func (m *mockEnterpriseRepo) GetOrganisationByID(ctx context.Context, id string) (*models.Organisation, error) {
	if org, ok := m.orgs[id]; ok {
		return org, nil
	}
	return nil, errors.New("org not found")
}

func (m *mockEnterpriseRepo) GetOrganisationByDomain(ctx context.Context, domain string) (*models.Organisation, error) {
	for _, org := range m.orgs {
		if org.Domain == domain {
			return org, nil
		}
	}
	return nil, errors.New("org not found")
}

func (m *mockEnterpriseRepo) AddOrgMember(ctx context.Context, member *models.OrgMember) error {
	member.ID = "mem-1"
	m.members[member.OrgID] = append(m.members[member.OrgID], *member)
	return nil
}

func (m *mockEnterpriseRepo) GetOrgMembers(ctx context.Context, orgID string) ([]models.OrgMember, error) {
	return m.members[orgID], nil
}

func (m *mockEnterpriseRepo) GetOrgMember(ctx context.Context, orgID, userID string) (*models.OrgMember, error) {
	for _, mem := range m.members[orgID] {
		if mem.UserID == userID {
			return &mem, nil
		}
	}
	return nil, errors.New("member not found")
}

func (m *mockEnterpriseRepo) UpdateMemberCredits(ctx context.Context, orgID, userID string, allotted, used int) error {
	return nil
}

func (m *mockEnterpriseRepo) CreateLearningPath(ctx context.Context, path *models.LearningPath, steps []models.LearningPathStep) error {
	path.ID = "path-1"
	m.paths[path.ID] = path
	m.pathSteps[path.ID] = steps
	return nil
}

func (m *mockEnterpriseRepo) GetLearningPathByID(ctx context.Context, id string) (*models.LearningPath, []models.LearningPathStep, error) {
	if p, ok := m.paths[id]; ok {
		return p, m.pathSteps[id], nil
	}
	return nil, nil, errors.New("path not found")
}

func (m *mockEnterpriseRepo) EnrolInLearningPath(ctx context.Context, enrolment *models.LearningPathEnrolment) error {
	key := enrolment.PathID + ":" + enrolment.UserID
	m.enrolments[key] = enrolment
	return nil
}

func (m *mockEnterpriseRepo) GetEnrolment(ctx context.Context, pathID, userID string) (*models.LearningPathEnrolment, error) {
	key := pathID + ":" + userID
	if e, ok := m.enrolments[key]; ok {
		return e, nil
	}
	return nil, errors.New("not enrolled")
}

func (m *mockEnterpriseRepo) UpdateEnrolmentProgress(ctx context.Context, pathID, userID string, stepsCompleted int) error {
	key := pathID + ":" + userID
	if e, ok := m.enrolments[key]; ok {
		e.StepsCompleted = stepsCompleted
	}
	return nil
}

func (m *mockEnterpriseRepo) AllocateStipend(ctx context.Context, stipend *models.CorporateStipend) error {
	return nil
}

func (m *mockEnterpriseRepo) GetOrgStipends(ctx context.Context, orgID string) ([]models.CorporateStipend, error) {
	return []models.CorporateStipend{}, nil
}

func (m *mockEnterpriseRepo) GetOrgSkillMatrix(ctx context.Context, orgID string) (*domain.OrgSkillMatrixDTO, error) {
	return &domain.OrgSkillMatrixDTO{OrgID: orgID}, nil
}

func (m *mockEnterpriseRepo) ListSCIMUsers(ctx context.Context, limit, offset int) ([]domain.SCIMUserResource, int, error) {
	return []domain.SCIMUserResource{}, 0, nil
}

func (m *mockEnterpriseRepo) CreateSCIMUser(ctx context.Context, req *domain.CreateSCIMUserRequest) (*domain.SCIMUserResource, error) {
	return &domain.SCIMUserResource{ID: "scim-1", UserName: req.UserName}, nil
}

func (m *mockEnterpriseRepo) GetSCIMUser(ctx context.Context, id string) (*domain.SCIMUserResource, error) {
	return &domain.SCIMUserResource{ID: id, UserName: "user@enterprise.com", Active: true}, nil
}

func (m *mockEnterpriseRepo) PatchSCIMUser(ctx context.Context, id string, req *domain.SCIMPatchRequest) (*domain.SCIMUserResource, error) {
	active := true
	for _, op := range req.Operations {
		if op.Path == "active" {
			if b, ok := op.Value.(bool); ok {
				active = b
			}
		}
	}
	return &domain.SCIMUserResource{ID: id, UserName: "user@enterprise.com", Active: active}, nil
}

func (m *mockEnterpriseRepo) DeleteSCIMUser(ctx context.Context, id string) error {
	return nil
}

func TestEnterpriseOrganisationFlow(t *testing.T) {
	repo := newMockEnterpriseRepo()
	uc := usecase.NewEnterpriseUsecase(repo)
	ctx := context.Background()

	org, err := uc.CreateOrganisation(ctx, "owner-1", domain.CreateOrgInput{
		Name:         "Acme Corp",
		BillingEmail: "billing@acme.com",
		SeatCount:    50,
		Domain:       "acme.com",
	})
	if err != nil {
		t.Fatalf("create org error: %v", err)
	}
	if org.ID == "" || org.Name != "Acme Corp" {
		t.Errorf("unexpected org: %+v", org)
	}

	mem, err := uc.AddMember(ctx, "owner-1", org.ID, domain.AddMemberInput{
		UserID:         "emp-1",
		Role:           "member",
		CreditAllotted: 10,
	})
	if err != nil {
		t.Fatalf("add member error: %v", err)
	}
	if mem.UserID != "emp-1" {
		t.Errorf("expected emp-1, got %s", mem.UserID)
	}

	dash, err := uc.GetOrgDashboard(ctx, "owner-1", org.ID)
	if err != nil {
		t.Fatalf("get dashboard error: %v", err)
	}
	if dash.MemberCount < 2 {
		t.Errorf("expected at least 2 members (owner + emp), got %d", dash.MemberCount)
	}
}

func TestLearningPathFlow(t *testing.T) {
	repo := newMockEnterpriseRepo()
	uc := usecase.NewEnterpriseUsecase(repo)
	ctx := context.Background()

	path, err := uc.CreateLearningPath(ctx, "mentor-1", domain.CreateLearningPathInput{
		Title: "Go Cloud Architect",
		Steps: []domain.CreatePathStepInput{
			{Title: "Concurrency in Go", StepType: "session", OrderIndex: 1},
			{Title: "Microservices with gRPC", StepType: "series", OrderIndex: 2},
		},
	})
	if err != nil {
		t.Fatalf("create path error: %v", err)
	}

	enrol, err := uc.EnrolInLearningPath(ctx, "user-1", path.ID)
	if err != nil {
		t.Fatalf("enrol error: %v", err)
	}
	if enrol.TotalSteps != 2 || enrol.StepsCompleted != 0 {
		t.Errorf("unexpected enrolment: %+v", enrol)
	}

	adv, err := uc.AdvanceProgress(ctx, "user-1", path.ID)
	if err != nil {
		t.Fatalf("advance error: %v", err)
	}
	if adv.StepsCompleted != 1 {
		t.Errorf("expected 1 step completed, got %d", adv.StepsCompleted)
	}
}

func TestSCIMFlow(t *testing.T) {
	repo := newMockEnterpriseRepo()
	uc := usecase.NewEnterpriseUsecase(repo)
	ctx := context.Background()

	// ServiceProviderConfig & Schemas discovery
	cfg := uc.GetSCIMServiceProviderConfig()
	if !cfg.Patch.Supported {
		t.Errorf("expected SCIM patch supported to be true")
	}
	schemas := uc.GetSCIMSchemas()
	if schemas == nil {
		t.Errorf("expected schemas discovery response")
	}

	// Patch user active = false
	patchReq := &domain.SCIMPatchRequest{
		Schemas: []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
		Operations: []domain.SCIMPatchOperation{
			{Op: "replace", Path: "active", Value: false},
		},
	}
	res, err := uc.PatchSCIMUser(ctx, "user-1", patchReq)
	if err != nil {
		t.Fatalf("patch scim user failed: %v", err)
	}
	if res.Active {
		t.Errorf("expected user to be deactivated, got active=true")
	}
}
