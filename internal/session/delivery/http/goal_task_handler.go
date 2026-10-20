package http

import (
	"net/http"

	"promentor/internal/session/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

type GoalTaskHandler struct {
	GUsecase domain.GoalTaskUsecase
}

func NewGoalTaskHandler(gu domain.GoalTaskUsecase) *GoalTaskHandler {
	return &GoalTaskHandler{GUsecase: gu}
}

// CreateTask godoc
// @Summary      Create project goal task
// @Description  Creates a new kanban task for a mentee project roadmap
// @Tags         goals
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateGoalTaskRequest true "Task details"
// @Success      201     {object} respond.StandardResponse
// @Router       /goals/tasks [post]
func (h *GoalTaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	role, _ := middleware.RoleFromCtx(r)
	var req domain.CreateGoalTaskRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if role == "mentor" && req.MentorID == "" {
		req.MentorID = userID
	} else if req.MenteeID == "" {
		req.MenteeID = userID
	}

	task, err := h.GUsecase.CreateTask(r.Context(), userID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, task)
}

// ListTasks godoc
// @Summary      List goal tasks
// @Description  Returns kanban tasks filtered by status
// @Tags         goals
// @Security     BearerAuth
// @Produce      json
// @Param        status query    string false "Status filter (todo, in_progress, in_review, completed)"
// @Success      200    {object} respond.StandardResponse
// @Router       /goals/tasks [get]
func (h *GoalTaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	role, _ := middleware.RoleFromCtx(r)
	status := r.URL.Query().Get("status")

	tasks, err := h.GUsecase.ListTasks(r.Context(), userID, role, status)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, tasks)
}

// UpdateTaskStatus godoc
// @Summary      Update goal task column status
// @Description  Moves a task across the kanban columns
// @Tags         goals
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                             true "Task ID"
// @Param        request body     domain.UpdateGoalTaskStatusRequest true "New status"
// @Success      200     {object} respond.StandardResponse
// @Router       /goals/tasks/{id}/status [patch]
func (h *GoalTaskHandler) UpdateTaskStatus(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	taskID := chi.URLParam(r, "id")

	var req domain.UpdateGoalTaskStatusRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.GUsecase.UpdateStatus(r.Context(), userID, taskID, req.Status); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "task status updated"})
}

// ReviewTask godoc
// @Summary      Review mentee goal task
// @Description  Mentor leaves feedback and approves/marks task completed
// @Tags         goals
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                       true "Task ID"
// @Param        request body     domain.ReviewGoalTaskRequest true "Mentor review"
// @Success      200     {object} respond.StandardResponse
// @Router       /goals/tasks/{id}/review [post]
func (h *GoalTaskHandler) ReviewTask(w http.ResponseWriter, r *http.Request) {
	mentorID, _ := middleware.UserIDFromCtx(r)
	taskID := chi.URLParam(r, "id")

	var req domain.ReviewGoalTaskRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.GUsecase.ReviewTask(r.Context(), mentorID, taskID, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "task review submitted"})
}

// DeleteTask godoc
// @Summary      Delete goal task
// @Description  Removes a task from the goal board
// @Tags         goals
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Task ID"
// @Success      200 {object} respond.StandardResponse
// @Router       /goals/tasks/{id} [delete]
func (h *GoalTaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	taskID := chi.URLParam(r, "id")

	if err := h.GUsecase.DeleteTask(r.Context(), userID, taskID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "task deleted"})
}
