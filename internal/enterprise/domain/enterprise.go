package domain

import (
	"context"

	"promentor/pkg/models"
)

type CreateOrgInput struct {
	Name         string `json:"name"`
	BillingEmail string `json:"billing_email"`
	SeatCount    int    `json:"seat_count"`
	Domain       string `json:"domain"`
}

type AddMemberInput struct {
	UserID         string `json:"user_id"`
	Role           string `json:"role"` // 'admin', 'member'
	CreditAllotted int    `json:"credit_allotted"`
}

type CreateLearningPathInput struct {
	OrgID       string                `json:"org_id"`
	Title       string                `json:"title"`
	Description string                `json:"description"`
	IsPublic    bool                  `json:"is_public"`
	Steps       []CreatePathStepInput `json:"steps"`
}

type CreatePathStepInput struct {
	StepType   string `json:"step_type"` // 'series', 'session', 'content'
	RefID      string `json:"ref_id"`
	Title      string `json:"title"`
	OrderIndex int    `json:"order_index"`
}

type OrgDashboard struct {
	Organisation   *models.Organisation `json:"organisation"`
	MemberCount    int                  `json:"member_count"`
	TotalCredits   int                  `json:"total_credits"`
	UsedCredits    int                  `json:"used_credits"`
	ActivePaths    int                  `json:"active_paths"`
}

type AllocateStipendInput struct {
	UserID                string `json:"user_id"`
	MonthlyAllowanceCents int64  `json:"monthly_allowance_cents"`
}

type OrgSkillHeatmapItem struct {
	Skill           string  `json:"skill"`
	ProficientCount int     `json:"proficient_count"`
	LearningCount   int     `json:"learning_count"`
	AverageRating   float64 `json:"average_rating"`
}

type OrgSkillMatrixDTO struct {
	OrgID        string                `json:"org_id"`
	TotalMembers int                   `json:"total_members"`
	Skills       []OrgSkillHeatmapItem `json:"skills"`
}

// SCIM 2.0 RFC 7644 schemas
type SCIMUserResource struct {
	Schemas  []string `json:"schemas"`
	ID       string   `json:"id"`
	UserName string   `json:"userName"`
	Name     struct {
		GivenName  string `json:"givenName"`
		FamilyName string `json:"familyName"`
	} `json:"name"`
	Emails []struct {
		Value   string `json:"value"`
		Primary bool   `json:"primary"`
	} `json:"emails"`
	Active bool `json:"active"`
}

type SCIMListResponse struct {
	Schemas      []string           `json:"schemas"`
	TotalResults int                `json:"totalResults"`
	StartIndex   int                `json:"startIndex"`
	ItemsPerPage int                `json:"itemsPerPage"`
	Resources    []SCIMUserResource `json:"Resources"`
}

type CreateSCIMUserRequest struct {
	Schemas  []string `json:"schemas"`
	UserName string   `json:"userName"`
	Name     struct {
		GivenName  string `json:"givenName"`
		FamilyName string `json:"familyName"`
	} `json:"name"`
	Emails []struct {
		Value   string `json:"value"`
		Primary bool   `json:"primary"`
	} `json:"emails"`
	Active *bool `json:"active"`
}

type SCIMPatchOperation struct {
	Op    string      `json:"op"`
	Path  string      `json:"path,omitempty"`
	Value interface{} `json:"value"`
}

type SCIMPatchRequest struct {
	Schemas    []string             `json:"schemas"`
	Operations []SCIMPatchOperation `json:"Operations"`
}

type SCIMServiceProviderConfig struct {
	Schemas          []string `json:"schemas"`
	DocumentationURI string   `json:"documentationUri,omitempty"`
	Patch            struct {
		Supported bool `json:"supported"`
	} `json:"patch"`
	Bulk struct {
		Supported      bool `json:"supported"`
		MaxOperations  int  `json:"maxOperations"`
		MaxPayloadSize int  `json:"maxPayloadSize"`
	} `json:"bulk"`
	Filter struct {
		Supported  bool `json:"supported"`
		MaxResults int  `json:"maxResults"`
	} `json:"filter"`
	ChangePassword struct {
		Supported bool `json:"supported"`
	} `json:"changePassword"`
	Sort struct {
		Supported bool `json:"supported"`
	} `json:"sort"`
	Etag struct {
		Supported bool `json:"supported"`
	} `json:"etag"`
	AuthenticationSchemes []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		SpecURI     string `json:"specUri"`
		Type        string `json:"type"`
		Primary     bool   `json:"primary"`
	} `json:"authenticationSchemes"`
}

type EnterpriseRepository interface {
	CreateOrganisation(ctx context.Context, org *models.Organisation) error
	GetOrganisationByID(ctx context.Context, id string) (*models.Organisation, error)
	GetOrganisationByDomain(ctx context.Context, domain string) (*models.Organisation, error)

	AddOrgMember(ctx context.Context, member *models.OrgMember) error
	GetOrgMembers(ctx context.Context, orgID string) ([]models.OrgMember, error)
	GetOrgMember(ctx context.Context, orgID, userID string) (*models.OrgMember, error)
	UpdateMemberCredits(ctx context.Context, orgID, userID string, allotted, used int) error

	CreateLearningPath(ctx context.Context, path *models.LearningPath, steps []models.LearningPathStep) error
	GetLearningPathByID(ctx context.Context, id string) (*models.LearningPath, []models.LearningPathStep, error)
	EnrolInLearningPath(ctx context.Context, enrolment *models.LearningPathEnrolment) error
	GetEnrolment(ctx context.Context, pathID, userID string) (*models.LearningPathEnrolment, error)
	UpdateEnrolmentProgress(ctx context.Context, pathID, userID string, stepsCompleted int) error

	// Stipends & Matrix
	AllocateStipend(ctx context.Context, stipend *models.CorporateStipend) error
	GetOrgStipends(ctx context.Context, orgID string) ([]models.CorporateStipend, error)
	GetOrgSkillMatrix(ctx context.Context, orgID string) (*OrgSkillMatrixDTO, error)

	// SCIM 2.0
	ListSCIMUsers(ctx context.Context, limit, offset int) ([]SCIMUserResource, int, error)
	CreateSCIMUser(ctx context.Context, req *CreateSCIMUserRequest) (*SCIMUserResource, error)
	GetSCIMUser(ctx context.Context, id string) (*SCIMUserResource, error)
	PatchSCIMUser(ctx context.Context, id string, req *SCIMPatchRequest) (*SCIMUserResource, error)
	DeleteSCIMUser(ctx context.Context, id string) error
}

type EnterpriseUsecase interface {
	CreateOrganisation(ctx context.Context, ownerID string, input CreateOrgInput) (*models.Organisation, error)
	GetOrganisation(ctx context.Context, id string) (*models.Organisation, error)
	AddMember(ctx context.Context, requesterID, orgID string, input AddMemberInput) (*models.OrgMember, error)
	GetMembers(ctx context.Context, requesterID, orgID string) ([]models.OrgMember, error)
	GetOrgDashboard(ctx context.Context, requesterID, orgID string) (*OrgDashboard, error)

	CreateLearningPath(ctx context.Context, creatorID string, input CreateLearningPathInput) (*models.LearningPath, error)
	GetLearningPath(ctx context.Context, id string) (*models.LearningPath, []models.LearningPathStep, error)
	EnrolInLearningPath(ctx context.Context, userID, pathID string) (*models.LearningPathEnrolment, error)
	GetProgress(ctx context.Context, userID, pathID string) (*models.LearningPathEnrolment, error)
	AdvanceProgress(ctx context.Context, userID, pathID string) (*models.LearningPathEnrolment, error)

	// Stipends & Matrix
	AllocateStipend(ctx context.Context, requesterID, orgID string, input AllocateStipendInput) (*models.CorporateStipend, error)
	GetOrgStipends(ctx context.Context, requesterID, orgID string) ([]models.CorporateStipend, error)
	GetOrgSkillMatrix(ctx context.Context, requesterID, orgID string) (*OrgSkillMatrixDTO, error)

	// SCIM 2.0
	ListSCIMUsers(ctx context.Context, limit, offset int) (*SCIMListResponse, error)
	CreateSCIMUser(ctx context.Context, req *CreateSCIMUserRequest) (*SCIMUserResource, error)
	GetSCIMUser(ctx context.Context, id string) (*SCIMUserResource, error)
	PatchSCIMUser(ctx context.Context, id string, req *SCIMPatchRequest) (*SCIMUserResource, error)
	DeleteSCIMUser(ctx context.Context, id string) error
	GetSCIMServiceProviderConfig() *SCIMServiceProviderConfig
	GetSCIMSchemas() interface{}
}
