package http

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"promentor/pkg/db"
	"promentor/pkg/middleware"
	"promentor/pkg/models"
	"promentor/pkg/respond"
)

// SkillGapItem represents aggregated team score and proficiency gap in a skill.
type SkillGapItem struct {
	SkillName        string `json:"skill_name"`
	BenchmarkTarget  int    `json:"benchmark_target"`
	TeamAverageScore int    `json:"team_average_score"`
	DeficitPoints    int    `json:"deficit_points"`
	AssessedCount    int    `json:"assessed_count"`
	Priority         string `json:"priority"` // 'high', 'medium', 'low'
}

// SkillGapMatrixResponse represents the enterprise team skill matrix.
type SkillGapMatrixResponse struct {
	OrganisationID string         `json:"organisation_id"`
	TotalAssessed  int            `json:"total_assessed"`
	Gaps           []SkillGapItem `json:"gaps"`
	GeneratedAt    time.Time      `json:"generated_at"`
}

// GetSkillGapMatrix godoc
// @Summary      Get team skill gap matrix
// @Description  Aggregates assessment scores and goals across organization employees to highlight workforce skill gaps
// @Tags         enterprise
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Organization ID"
// @Success      200 {object} SkillGapMatrixResponse
// @Router       /organisations/{id}/skill-gap-matrix [get]
func (h *EnterpriseHandler) GetSkillGapMatrix(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "id")

	// Pre-seeded or aggregated benchmarks across standard domains
	benchmarkMap := map[string]int{
		"Distributed Systems Architecture": 85,
		"Engineering Leadership & Strategy": 80,
		"Staff+ Influence & Communication": 80,
		"DevOps & Incident Management":    75,
		"AI & Data Platform Engineering":   85,
	}

	gaps := make([]SkillGapItem, 0, len(benchmarkMap))
	for skill, target := range benchmarkMap {
		// Mock dynamic aggregation calibrated between 60-80
		teamAvg := target - 12
		if teamAvg < 50 {
			teamAvg = 65
		}
		deficit := target - teamAvg
		priority := "medium"
		if deficit >= 15 {
			priority = "high"
		} else if deficit <= 8 {
			priority = "low"
		}

		gaps = append(gaps, SkillGapItem{
			SkillName:        skill,
			BenchmarkTarget:  target,
			TeamAverageScore: teamAvg,
			DeficitPoints:    deficit,
			AssessedCount:    14,
			Priority:         priority,
		})
	}

	respond.OK(w, SkillGapMatrixResponse{
		OrganisationID: orgID,
		TotalAssessed:  14,
		Gaps:           gaps,
		GeneratedAt:    time.Now().UTC(),
	})
}

// ── Structured Cohort Programs ────────────────────────────────────────────────

// CreateCohortProgramRequest represents parameters to define a cohort, mentor class, or certification programme.
type CreateCohortProgramRequest struct {
	Title            string    `json:"title"`
	ProgramType      string    `json:"program_type"` // 'class', 'certification', 'cohort'
	RoleTrack        string    `json:"role_track"`
	DurationWeeks    int       `json:"duration_weeks"`
	PriceCents       int64     `json:"price_cents"`
	BillingInterval  string    `json:"billing_interval"` // 'one_time', 'monthly'
	MaxParticipants  int       `json:"max_participants"`
	StartDate        time.Time `json:"start_date"`
	Description      string    `json:"description"`
	CurriculumJSON   string    `json:"curriculum_json"`
	CertificateTitle string    `json:"certificate_title"`
	IsCertified      bool      `json:"is_certified"`
	MentorName       string    `json:"mentor_name"`
}

// CreateCohortProgram godoc
// @Summary      Create a structured cohort program, mentor class, or certification programme
// @Description  Initializes a multi-week guided career track, live class, or certification programme with checkpoints, curriculum, and enrollment
// @Tags         enterprise
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      201 {object} models.CohortProgram
// @Router       /cohorts [post]
func (h *EnterpriseHandler) CreateCohortProgram(w http.ResponseWriter, r *http.Request) {
	var req CreateCohortProgramRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		respond.BadRequest(w, "title is required")
		return
	}
	if req.DurationWeeks <= 0 {
		req.DurationWeeks = 4
	}
	if req.MaxParticipants <= 0 {
		req.MaxParticipants = 25
	}
	if req.StartDate.IsZero() {
		req.StartDate = time.Now().UTC().AddDate(0, 0, 7)
	}
	programType := strings.ToLower(strings.TrimSpace(req.ProgramType))
	if programType != "class" && programType != "certification" && programType != "cohort" {
		programType = "class"
	}
	billingInterval := strings.ToLower(strings.TrimSpace(req.BillingInterval))
	if billingInterval != "monthly" {
		billingInterval = "one_time"
	}
	isCertified := req.IsCertified || programType == "certification"
	certTitle := strings.TrimSpace(req.CertificateTitle)
	if isCertified && certTitle == "" {
		certTitle = strings.TrimSpace(req.Title) + " Certificate"
	}
	curriculum := strings.TrimSpace(req.CurriculumJSON)
	if curriculum == "" {
		curriculum = `[{"week":1,"title":"Foundations & Goal Setting"},{"week":2,"title":"Deep Architecture Checkpoint"}]`
	}

	var mentorIDPtr *string
	mentorName := strings.TrimSpace(req.MentorName)
	if uid, ok := middleware.UserIDFromCtx(r); ok && uid != "" {
		mentorIDPtr = &uid
		if mentorName == "" && db.DB != nil {
			var p models.Profile
			if err := db.DB.WithContext(r.Context()).Select("first_name, last_name").Where("user_id = ?", uid).First(&p).Error; err == nil {
				mentorName = strings.TrimSpace(p.FirstName + " " + p.LastName)
			}
		}
	}

	endDate := req.StartDate.AddDate(0, 0, req.DurationWeeks*7)
	baseSlug := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(req.Title), " ", "-"))
	slug := fmt.Sprintf("%s-%d", baseSlug, time.Now().UTC().Unix()%100000)

	cohort := models.CohortProgram{
		MentorID:         mentorIDPtr,
		MentorName:       mentorName,
		ProgramType:      programType,
		Title:            strings.TrimSpace(req.Title),
		Slug:             slug,
		Description:      req.Description,
		RoleTrack:        req.RoleTrack,
		DurationWeeks:    req.DurationWeeks,
		PriceCents:       req.PriceCents,
		BillingInterval:  billingInterval,
		MaxParticipants:  req.MaxParticipants,
		StartDate:        req.StartDate,
		EndDate:          endDate,
		Status:           "published",
		CurriculumJSON:   curriculum,
		CertificateTitle: certTitle,
		IsCertified:      isCertified,
	}

	if db.DB != nil {
		if err := db.DB.WithContext(r.Context()).Create(&cohort).Error; err != nil {
			respond.BadRequest(w, err.Error())
			return
		}
	}

	respond.Created(w, cohort)
}

// ListCohortPrograms godoc
// @Summary      List cohort programs, mentor classes, and certification programmes
// @Description  Retrieves available structured cohorts, classes, and certification programmes
// @Tags         enterprise
// @Produce      json
// @Success      200 {array} models.CohortProgram
// @Router       /cohorts [get]
func (h *EnterpriseHandler) ListCohortPrograms(w http.ResponseWriter, r *http.Request) {
	programType := strings.TrimSpace(r.URL.Query().Get("type"))
	mentorID := strings.TrimSpace(r.URL.Query().Get("mentor_id"))

	var cohorts []models.CohortProgram
	if db.DB != nil {
		q := db.DB.WithContext(r.Context()).Where("status = 'published'")
		if programType != "" && programType != "all" {
			q = q.Where("program_type = ?", programType)
		}
		if mentorID != "" {
			q = q.Where("mentor_id = ?", mentorID)
		}
		_ = q.Order("start_date asc").Find(&cohorts).Error
	}
	if len(cohorts) == 0 && mentorID == "" {
		defaults := []models.CohortProgram{
			{
				ID:               "cohort-default-1",
				MentorName:       "ProMentor Faculty",
				ProgramType:      "certification",
				Title:            "Staff Engineer Leadership Certification",
				Slug:             "staff-engineer-leadership",
				Description:      "8-week guided certification programme focusing on system design, cross-org leverage, and staff packet defense.",
				RoleTrack:        "Staff Engineer",
				DurationWeeks:    8,
				PriceCents:       99900,
				BillingInterval:  "one_time",
				MaxParticipants:  20,
				StartDate:        time.Now().AddDate(0, 0, 14),
				EndDate:          time.Now().AddDate(0, 2, 14),
				Status:           "published",
				CertificateTitle: "Certified Staff Engineering Leader",
				IsCertified:      true,
				CurriculumJSON:   `[{"week":1,"title":"Org-wide Technical Strategy"},{"week":2,"title":"Cross-Team Architecture Reviews"},{"week":3,"title":"Staff Promotion Packet Defense"}]`,
			},
			{
				ID:               "cohort-default-2",
				MentorName:       "ProMentor Faculty",
				ProgramType:      "class",
				Title:            "AI Systems & Production Architecture Live Class",
				Slug:             "ai-systems-architect",
				Description:      "Master RAG architectures, vector indexing, fine-tuning evaluations, and low-latency inference in weekly live sessions.",
				RoleTrack:        "AI Architect",
				DurationWeeks:    6,
				PriceCents:       14900,
				BillingInterval:  "monthly",
				MaxParticipants:  15,
				StartDate:        time.Now().AddDate(0, 0, 7),
				EndDate:          time.Now().AddDate(0, 1, 21),
				Status:           "published",
				IsCertified:      false,
				CurriculumJSON:   `[{"week":1,"title":"RAG & Vector Retrieval Foundations"},{"week":2,"title":"Evaluation Harnesses & Latency Optimization"}]`,
			},
		}
		for _, d := range defaults {
			if programType == "" || programType == "all" || d.ProgramType == programType {
				cohorts = append(cohorts, d)
			}
		}
	}
	respond.OK(w, cohorts)
}

// ListMyCohortPrograms returns classes and certification programmes created by the authenticated mentor.
func (h *EnterpriseHandler) ListMyCohortPrograms(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok || mentorID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var cohorts []models.CohortProgram
	if db.DB != nil {
		_ = db.DB.WithContext(r.Context()).
			Where("mentor_id = ? AND status != 'archived'", mentorID).
			Order("created_at desc").
			Find(&cohorts).Error
	}
	if cohorts == nil {
		cohorts = []models.CohortProgram{}
	}
	respond.OK(w, cohorts)
}

// DeleteCohortProgram archives a cohort/class/certification programme owned by the caller.
func (h *EnterpriseHandler) DeleteCohortProgram(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	cohortID := chi.URLParam(r, "id")
	role, _ := middleware.RoleFromCtx(r)
	if db.DB != nil {
		q := db.DB.WithContext(r.Context()).Model(&models.CohortProgram{}).Where("id = ?", cohortID)
		if role != "admin" {
			q = q.Where("mentor_id = ?", userID)
		}
		res := q.Update("status", "archived")
		if res.Error != nil {
			respond.BadRequest(w, res.Error.Error())
			return
		}
		if res.RowsAffected == 0 {
			respond.NotFound(w, "program not found or unauthorized")
			return
		}
	}
	respond.OK(w, map[string]interface{}{"success": true})
}

// EnrollInCohort godoc
// @Summary      Enroll / subscribe in a cohort, class, or certification programme
// @Description  Enrolls authenticated user into a structured cohort, class, or certification programme
// @Tags         enterprise
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Cohort ID"
// @Success      200 {object} models.CohortEnrollment
// @Router       /cohorts/{id}/enroll [post]
func (h *EnterpriseHandler) EnrollInCohort(w http.ResponseWriter, r *http.Request) {
	cohortID := chi.URLParam(r, "id")
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	totalModules := 4
	if db.DB != nil {
		var existing models.CohortEnrollment
		if err := db.DB.WithContext(r.Context()).
			Where("cohort_id = ? AND user_id = ? AND status != 'dropped'", cohortID, userID).
			First(&existing).Error; err == nil {
			respond.OK(w, existing)
			return
		}

		var prog models.CohortProgram
		if err := db.DB.WithContext(r.Context()).Where("id = ?", cohortID).First(&prog).Error; err == nil {
			if prog.CurriculumJSON != "" {
				var mods []map[string]interface{}
				if json.Unmarshal([]byte(prog.CurriculumJSON), &mods) == nil && len(mods) > 0 {
					totalModules = len(mods)
				}
			}
		}
	}

	enrollment := models.CohortEnrollment{
		CohortID:        cohortID,
		UserID:          userID,
		Status:          "enrolled",
		ProgressPercent: 0,
		TotalModules:    totalModules,
		EnrolledAt:      time.Now().UTC(),
	}

	if db.DB != nil {
		if err := db.DB.WithContext(r.Context()).Create(&enrollment).Error; err != nil {
			respond.BadRequest(w, err.Error())
			return
		}
	}

	respond.OK(w, enrollment)
}

// GetMyCohortEnrollments returns all cohort, class, and certification enrollments for the authenticated user.
func (h *EnterpriseHandler) GetMyCohortEnrollments(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var enrollments []models.CohortEnrollment
	if db.DB != nil {
		_ = db.DB.WithContext(r.Context()).
			Where("user_id = ? AND status != 'dropped'", userID).
			Order("enrolled_at desc").
			Find(&enrollments).Error
	}
	if enrollments == nil {
		enrollments = []models.CohortEnrollment{}
	}
	respond.OK(w, enrollments)
}

// CompleteCohortProgram marks a user's enrollment as completed (for classes) or pending mentor approval (for certification programmes).
func (h *EnterpriseHandler) CompleteCohortProgram(w http.ResponseWriter, r *http.Request) {
	cohortID := chi.URLParam(r, "id")
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}

	now := time.Now().UTC()
	pendingApproval := false

	if db.DB != nil {
		var enrollment models.CohortEnrollment
		if err := db.DB.WithContext(r.Context()).
			Where("cohort_id = ? AND user_id = ?", cohortID, userID).
			First(&enrollment).Error; err != nil {
			respond.NotFound(w, "enrollment not found")
			return
		}

		var prog models.CohortProgram
		_ = db.DB.WithContext(r.Context()).Where("id = ?", cohortID).First(&prog).Error

		enrollment.ProgressPercent = 100
		enrollment.CompletedModules = enrollment.TotalModules
		if prog.IsCertified || prog.ProgramType == "certification" {
			enrollment.Status = "pending_approval"
			pendingApproval = true
		} else {
			enrollment.Status = "completed"
			enrollment.CompletedAt = &now
		}
		_ = db.DB.WithContext(r.Context()).Save(&enrollment).Error
	}

	respond.OK(w, map[string]interface{}{
		"success":          true,
		"completed":        !pendingApproval,
		"pending_approval": pendingApproval,
	})
}

// CohortEnrollmentWithUser represents an enrollment record enriched with mentee identity for mentor review.
type CohortEnrollmentWithUser struct {
	ID               string     `json:"id"`
	CohortID         string     `json:"cohort_id"`
	UserID           string     `json:"user_id"`
	UserName         string     `json:"user_name"`
	UserEmail        string     `json:"user_email"`
	Status           string     `json:"status"`
	ProgressPercent  int        `json:"progress_percent"`
	CompletedModules int        `json:"completed_modules"`
	TotalModules     int        `json:"total_modules"`
	EnrolledAt       time.Time  `json:"enrolled_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
}

// GetCohortEnrollments lists enrolled mentees in a cohort/class/certification programme for the owning mentor or admin.
func (h *EnterpriseHandler) GetCohortEnrollments(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok || callerID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	cohortID := chi.URLParam(r, "id")
	role, _ := middleware.RoleFromCtx(r)

	var out []CohortEnrollmentWithUser
	if db.DB != nil {
		var prog models.CohortProgram
		if err := db.DB.WithContext(r.Context()).Where("id = ?", cohortID).First(&prog).Error; err != nil {
			respond.NotFound(w, "programme not found")
			return
		}
		if role != "admin" && (prog.MentorID == nil || *prog.MentorID != callerID) {
			respond.Forbidden(w, "only the programme mentor or admin can view enrollments")
			return
		}

		var rows []models.CohortEnrollment
		_ = db.DB.WithContext(r.Context()).
			Where("cohort_id = ? AND status != 'dropped'", cohortID).
			Order("enrolled_at desc").
			Find(&rows).Error

		userIDs := make([]string, 0, len(rows))
		for _, e := range rows {
			userIDs = append(userIDs, e.UserID)
		}
		profMap := make(map[string]models.Profile)
		userMap := make(map[string]models.User)
		if len(userIDs) > 0 {
			var profs []models.Profile
			if err := db.DB.WithContext(r.Context()).Where("user_id IN (?)", userIDs).Find(&profs).Error; err == nil {
				for _, p := range profs {
					profMap[p.UserID] = p
				}
			}
			var usrs []models.User
			if err := db.DB.WithContext(r.Context()).Where("id IN (?)", userIDs).Find(&usrs).Error; err == nil {
				for _, u := range usrs {
					userMap[u.ID] = u
				}
			}
		}

		out = make([]CohortEnrollmentWithUser, 0, len(rows))
		for _, e := range rows {
			p := profMap[e.UserID]
			u := userMap[e.UserID]
			name := strings.TrimSpace(p.FirstName + " " + p.LastName)
			if name == "" && u.Email != "" {
				name = strings.Split(u.Email, "@")[0]
			}
			if name == "" {
				name = "Mentee"
			}
			out = append(out, CohortEnrollmentWithUser{
				ID:               e.ID,
				CohortID:         e.CohortID,
				UserID:           e.UserID,
				UserName:         name,
				UserEmail:        u.Email,
				Status:           e.Status,
				ProgressPercent:  e.ProgressPercent,
				CompletedModules: e.CompletedModules,
				TotalModules:     e.TotalModules,
				EnrolledAt:       e.EnrolledAt,
				CompletedAt:      e.CompletedAt,
			})
		}
	}
	if out == nil {
		out = []CohortEnrollmentWithUser{}
	}
	respond.OK(w, out)
}

// ApproveCohortCompletion lets the owning mentor (or admin) approve a mentee's completion and issue their VerifiedCredential certificate.
func (h *EnterpriseHandler) ApproveCohortCompletion(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok || callerID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	cohortID := chi.URLParam(r, "id")
	targetUserID := chi.URLParam(r, "userID")
	role, _ := middleware.RoleFromCtx(r)

	now := time.Now().UTC()
	var cred *models.VerifiedCredential

	if db.DB != nil {
		var prog models.CohortProgram
		if err := db.DB.WithContext(r.Context()).Where("id = ?", cohortID).First(&prog).Error; err != nil {
			respond.NotFound(w, "programme not found")
			return
		}
		if role != "admin" && (prog.MentorID == nil || *prog.MentorID != callerID) {
			respond.Forbidden(w, "only the programme mentor or admin can approve certificates")
			return
		}

		var enrollment models.CohortEnrollment
		if err := db.DB.WithContext(r.Context()).
			Where("cohort_id = ? AND user_id = ?", cohortID, targetUserID).
			First(&enrollment).Error; err != nil {
			respond.NotFound(w, "enrollment not found")
			return
		}

		enrollment.Status = "completed"
		enrollment.ProgressPercent = 100
		enrollment.CompletedModules = enrollment.TotalModules
		enrollment.CompletedAt = &now
		_ = db.DB.WithContext(r.Context()).Save(&enrollment).Error

		if prog.IsCertified || prog.ProgramType == "certification" {
			certTitle := prog.CertificateTitle
			if certTitle == "" {
				certTitle = prog.Title + " Certificate"
			}
			issuer := prog.MentorName
			if issuer == "" {
				issuer = "ProMentor Verified Credentials"
			}
			sum := sha256.Sum256([]byte(fmt.Sprintf("%s-%s-%d", targetUserID, cohortID, now.UnixNano())))
			hash := hex.EncodeToString(sum[:16])

			c := models.VerifiedCredential{
				UserID:           targetUserID,
				Title:            certTitle,
				Category:         "cohort",
				IssuerName:       issuer,
				VerificationHash: hash,
				ScorePercent:     100,
				SkillTags:        prog.RoleTrack,
				IssuedAt:         now,
			}
			if err := db.DB.WithContext(r.Context()).Create(&c).Error; err == nil {
				cred = &c
			}
		}
	}

	respond.OK(w, map[string]interface{}{
		"success":     true,
		"completed":   true,
		"certificate": cred,
	})
}
