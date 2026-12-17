package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"promentor/internal/match/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

// MatchHandler handles HTTP requests for mentor matching and favorites.
type MatchHandler struct {
	MUsecase domain.MatchUsecase
}

func NewMatchHandler(mu domain.MatchUsecase) *MatchHandler {
	return &MatchHandler{MUsecase: mu}
}

// SearchMentors godoc
// @Summary      Search and match mentors
// @Description  Search mentors with full-text filters, criteria, or vector embeddings
// @Tags         match
// @Security     BearerAuth
// @Produce      json
// @Param        q                     query     string  false  "Search query"
// @Param        industry              query     string  false  "Industry filter"
// @Param        experience_level      query     string  false  "Experience level"
// @Param        skills                query     string  false  "Skills filter"
// @Param        language              query     string  false  "Language filter"
// @Param        timezone              query     string  false  "Timezone filter"
// @Param        goal                  query     string  false  "Goal text"
// @Param        min_rating            query     number  false  "Minimum rating"
// @Param        max_hourly_rate_cents query     integer false  "Max hourly rate in cents"
// @Param        vector                query     boolean false  "Use pgvector AI matching"
// @Success      200                   {object}  respond.StandardResponse{data=domain.MatchResult}
// @Failure      401                   {object}  respond.StandardResponse
// @Failure      500                   {object}  respond.StandardResponse
// @Router       /match/search [get]
func (h *MatchHandler) SearchMentors(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)

	var minRating float64
	if mr := r.URL.Query().Get("min_rating"); mr != "" {
		if v, err := strconv.ParseFloat(mr, 64); err == nil {
			minRating = v
		}
	}

	var maxHourlyRate int64
	if mr := r.URL.Query().Get("max_hourly_rate_cents"); mr != "" {
		if v, err := strconv.ParseInt(mr, 10, 64); err == nil {
			maxHourlyRate = v
		}
	}

	useVector := r.URL.Query().Get("vector") == "true"

	criteria := domain.SearchCriteria{
		Query:              r.URL.Query().Get("q"),
		Industry:           r.URL.Query().Get("industry"),
		ExperienceLevel:    r.URL.Query().Get("experience_level"),
		Skills:             r.URL.Query().Get("skills"),
		Language:           r.URL.Query().Get("language"),
		Timezone:           r.URL.Query().Get("timezone"),
		GoalText:           r.URL.Query().Get("goal"),
		MinRating:          minRating,
		MaxHourlyRateCents: maxHourlyRate,
		MenteeID:           userID,
		UseVector:          useVector,
	}

	mentors, err := h.MUsecase.GetMatchingMentors(r.Context(), criteria)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, domain.MatchResult{
		Mentors: mentors,
		Total:   len(mentors),
	})
}

// GuidedGoalSearch godoc
// @Summary      AI guided goal search
// @Description  Search mentors tailored specifically to articulated goals using embeddings
// @Tags         match
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.GuidedSearchRequest true "Goal search request"
// @Success      200     {object}  respond.StandardResponse{data=domain.MatchResult}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      500     {object}  respond.StandardResponse
// @Router       /match/guided [post]
func (h *MatchHandler) GuidedGoalSearch(w http.ResponseWriter, r *http.Request) {
	var req domain.GuidedSearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "invalid request body")
		return
	}

	mentors, err := h.MUsecase.GuidedGoalSearch(r.Context(), req)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, domain.MatchResult{
		Mentors: mentors,
		Total:   len(mentors),
	})
}

// AddFavorite godoc
// @Summary      Add mentor to favorites
// @Description  Marks a mentor as favorite for the authenticated mentee
// @Tags         match
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID path      string true "Mentor ID"
// @Success      200      {object}  respond.StandardResponse
// @Failure      400      {object}  respond.StandardResponse
// @Failure      401      {object}  respond.StandardResponse
// @Failure      500      {object}  respond.StandardResponse
// @Router       /match/favorites/{mentorID} [post]
func (h *MatchHandler) AddFavorite(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	mentorID := chi.URLParam(r, "mentorID")
	if mentorID == "" {
		respond.BadRequest(w, "mentorID is required")
		return
	}

	if err := h.MUsecase.AddFavorite(r.Context(), menteeID, mentorID); err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]string{"message": "mentor added to favorites"})
}

// RemoveFavorite godoc
// @Summary      Remove mentor from favorites
// @Description  Unfavorites a mentor for the authenticated mentee
// @Tags         match
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID path      string true "Mentor ID"
// @Success      200      {object}  respond.StandardResponse
// @Failure      400      {object}  respond.StandardResponse
// @Failure      401      {object}  respond.StandardResponse
// @Failure      500      {object}  respond.StandardResponse
// @Router       /match/favorites/{mentorID} [delete]
func (h *MatchHandler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	mentorID := chi.URLParam(r, "mentorID")
	if mentorID == "" {
		respond.BadRequest(w, "mentorID is required")
		return
	}

	if err := h.MUsecase.RemoveFavorite(r.Context(), menteeID, mentorID); err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]string{"message": "mentor removed from favorites"})
}

// GetFavorites godoc
// @Summary      Get favorite mentors
// @Description  Returns the list of favorite mentors for the authenticated mentee
// @Tags         match
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /match/favorites [get]
func (h *MatchHandler) GetFavorites(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	favs, err := h.MUsecase.GetFavorites(r.Context(), menteeID)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]interface{}{
		"favorites": favs,
		"total":     len(favs),
	})
}

// GetMentorCalendar godoc
// @Summary      Get mentor public calendar
// @Description  Returns upcoming available calendar slots for a mentor
// @Tags         match
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} respond.StandardResponse
// @Failure      400      {object} respond.StandardResponse
// @Failure      500      {object} respond.StandardResponse
// @Router       /match/mentors/{mentorID}/calendar [get]
func (h *MatchHandler) GetMentorCalendar(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	if mentorID == "" {
		mentorID = chi.URLParam(r, "id")
	}
	if mentorID == "" {
		respond.BadRequest(w, "mentorID is required")
		return
	}

	slots, err := h.MUsecase.GetMentorCalendar(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]interface{}{
		"mentor_id": mentorID,
		"slots":     slots,
		"total":     len(slots),
	})
}

// ListBadges godoc
// @Summary      List all available badges
// @Description  Returns all platform mentor endorsement and achievement badges
// @Tags         match
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /match/badges [get]
func (h *MatchHandler) ListBadges(w http.ResponseWriter, r *http.Request) {
	badges, err := h.MUsecase.ListBadges(r.Context())
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"badges": badges,
		"total":  len(badges),
	})
}

// GetMentorBadges godoc
// @Summary      Get mentor badges
// @Description  Returns all badges awarded to a specific mentor
// @Tags         match
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} respond.StandardResponse
// @Failure      400      {object} respond.StandardResponse
// @Failure      500      {object} respond.StandardResponse
// @Router       /match/mentors/{mentorID}/badges [get]
func (h *MatchHandler) GetMentorBadges(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	if mentorID == "" {
		respond.BadRequest(w, "mentorID is required")
		return
	}
	badges, err := h.MUsecase.GetMentorBadges(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"mentor_id": mentorID,
		"badges":    badges,
		"total":     len(badges),
	})
}

// AwardBadge godoc
// @Summary      Award badge to mentor
// @Description  Admin awards an endorsement or achievement badge to a mentor
// @Tags         match
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Param        badgeID  path     string true "Badge ID"
// @Success      200      {object} respond.StandardResponse
// @Failure      400      {object} respond.StandardResponse
// @Failure      401      {object} respond.StandardResponse
// @Failure      500      {object} respond.StandardResponse
// @Router       /match/mentors/{mentorID}/badges/{badgeID} [post]
func (h *MatchHandler) AwardBadge(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	mentorID := chi.URLParam(r, "mentorID")
	badgeID := chi.URLParam(r, "badgeID")
	if badgeID == "" {
		var body struct {
			BadgeID      string `json:"badge_id"`
			BadgeIDCamel string `json:"badgeId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			if body.BadgeID != "" {
				badgeID = body.BadgeID
			} else {
				badgeID = body.BadgeIDCamel
			}
		}
	}
	if mentorID == "" || badgeID == "" {
		respond.BadRequest(w, "mentorID and badgeID are required")
		return
	}
	if err := h.MUsecase.AwardBadge(r.Context(), mentorID, badgeID, adminID); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "badge awarded successfully"})
}

// GetRelationship godoc
// @Summary      Get mentor-mentee relationship details
// @Description  Returns relationship status, sessions count, notes, and milestones
// @Tags         match
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} respond.StandardResponse
// @Failure      400      {object} respond.StandardResponse
// @Failure      401      {object} respond.StandardResponse
// @Failure      500      {object} respond.StandardResponse
// @Router       /match/relationship/{mentorID} [get]
func (h *MatchHandler) GetRelationship(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	mentorID := chi.URLParam(r, "mentorID")
	if mentorID == "" {
		respond.BadRequest(w, "mentorID is required")
		return
	}
	rel, err := h.MUsecase.GetRelationship(r.Context(), mentorID, userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, rel)
}

// CreateSkillTree godoc
// @Summary      Create visual skill tree
// @Description  Creates a gamified structured skill progression tree with milestone nodes
// @Tags         match
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.CreateSkillTreeRequest true "Skill tree definition"
// @Success      201     {object}  respond.StandardResponse{data=domain.SkillTreeDTO}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Router       /skill-trees [post]
func (h *MatchHandler) CreateSkillTree(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateSkillTreeRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Title == "" || req.Domain == "" {
		respond.BadRequest(w, "title and domain are required")
		return
	}

	tree, err := h.MUsecase.CreateSkillTree(r.Context(), &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, tree)
}

// ListSkillTrees godoc
// @Summary      List skill trees
// @Description  Returns all visual skill trees with user's progress if authenticated
// @Tags         match
// @Produce      json
// @Param        domain query     string false "Domain filter (e.g. backend, devops)"
// @Success      200    {object}  respond.StandardResponse{data=[]domain.SkillTreeDTO}
// @Failure      500    {object}  respond.StandardResponse
// @Router       /skill-trees [get]
func (h *MatchHandler) ListSkillTrees(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	domainFilter := r.URL.Query().Get("domain")
	trees, err := h.MUsecase.ListSkillTrees(r.Context(), userID, domainFilter)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, trees)
}

// GetSkillTree godoc
// @Summary      Get skill tree by ID
// @Description  Returns detailed visual node tree with user completion states
// @Tags         match
// @Produce      json
// @Param        id  path      string true "Tree ID"
// @Success      200 {object}  respond.StandardResponse{data=domain.SkillTreeDTO}
// @Failure      404 {object}  respond.StandardResponse
// @Failure      500 {object}  respond.StandardResponse
// @Router       /skill-trees/{id} [get]
func (h *MatchHandler) GetSkillTree(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	treeID := chi.URLParam(r, "id")
	tree, err := h.MUsecase.GetSkillTree(r.Context(), userID, treeID)
	if err != nil {
		respond.NotFound(w, "skill tree not found")
		return
	}
	respond.OK(w, tree)
}

// UpdateNodeProgress godoc
// @Summary      Update skill node progress
// @Description  Marks a node on the skill tree as in_progress or completed
// @Tags         match
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path      string                           true "Tree ID"
// @Param        nodeID  path      string                           true "Node ID"
// @Param        request body      domain.UpdateNodeProgressRequest true "Progress status"
// @Success      200     {object}  respond.StandardResponse
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Router       /skill-trees/{id}/nodes/{nodeID}/progress [post]
func (h *MatchHandler) UpdateNodeProgress(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	nodeID := chi.URLParam(r, "nodeID")
	var req domain.UpdateNodeProgressRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.MUsecase.UpdateNodeProgress(r.Context(), userID, nodeID, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "progress updated"})
}

// CreateStudyCircle godoc
// @Summary      Create peer study circle
// @Description  Creates a peer learning group / study circle for collaborative mentorship
// @Tags         match
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.CreateStudyCircleRequest true "Circle definition"
// @Success      201     {object}  respond.StandardResponse{data=domain.StudyCircleDTO}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Router       /study-circles [post]
func (h *MatchHandler) CreateStudyCircle(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.CreateStudyCircleRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Name == "" || req.Topic == "" {
		respond.BadRequest(w, "name and topic are required")
		return
	}

	circle, err := h.MUsecase.CreateStudyCircle(r.Context(), userID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, circle)
}

// ListStudyCircles godoc
// @Summary      List study circles
// @Description  Returns active peer study circles
// @Tags         match
// @Produce      json
// @Param        topic query     string false "Topic filter"
// @Success      200   {object}  respond.StandardResponse{data=[]domain.StudyCircleDTO}
// @Failure      500   {object}  respond.StandardResponse
// @Router       /study-circles [get]
func (h *MatchHandler) ListStudyCircles(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	topic := r.URL.Query().Get("topic")
	circles, err := h.MUsecase.ListStudyCircles(r.Context(), userID, topic)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, circles)
}

// JoinStudyCircle godoc
// @Summary      Join study circle
// @Description  Adds the authenticated user to a study circle
// @Tags         match
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string true "Circle ID"
// @Success      200 {object}  respond.StandardResponse
// @Failure      400 {object}  respond.StandardResponse
// @Failure      401 {object}  respond.StandardResponse
// @Router       /study-circles/{id}/join [post]
func (h *MatchHandler) JoinStudyCircle(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	circleID := chi.URLParam(r, "id")
	if err := h.MUsecase.JoinStudyCircle(r.Context(), userID, circleID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "joined study circle"})
}

// LeaveStudyCircle godoc
// @Summary      Leave study circle
// @Description  Removes the authenticated user from a study circle
// @Tags         match
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string true "Circle ID"
// @Success      200 {object}  respond.StandardResponse
// @Failure      400 {object}  respond.StandardResponse
// @Failure      401 {object}  respond.StandardResponse
// @Router       /study-circles/{id}/leave [post]
func (h *MatchHandler) LeaveStudyCircle(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	circleID := chi.URLParam(r, "id")
	if err := h.MUsecase.LeaveStudyCircle(r.Context(), userID, circleID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "left study circle"})
}

// GetCircleMembers godoc
// @Summary      Get study circle members
// @Description  Returns all members of a study circle
// @Tags         match
// @Produce      json
// @Param        id  path      string true "Circle ID"
// @Success      200 {object}  respond.StandardResponse{data=[]domain.CircleMemberDTO}
// @Failure      500 {object}  respond.StandardResponse
// @Router       /study-circles/{id}/members [get]
func (h *MatchHandler) GetCircleMembers(w http.ResponseWriter, r *http.Request) {
	circleID := chi.URLParam(r, "id")
	members, err := h.MUsecase.GetCircleMembers(r.Context(), circleID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, members)
}

