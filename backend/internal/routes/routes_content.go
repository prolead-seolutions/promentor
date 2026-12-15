package routes

import (
	"promentor/pkg/middleware"

	"github.com/go-chi/chi/v5"
)

func registerContentAndNotifRoutes(r chi.Router, h *handlers) {
	// Content, Series, Bookmarks, Likes & Q&A
	r.Route("/content", func(r chi.Router) {
		r.Get("/", h.content.BrowseContent)
		r.Get("/trending", h.content.GetTrending)
		r.Get("/series", h.content.ListSeries)
		r.Get("/series/{id}", h.content.GetSeries)
		r.Get("/questions", h.content.ListQuestions)
		r.Get("/questions/{id}", h.content.GetQuestion)
		r.Get("/{id}", h.content.GetContent)
		r.Get("/{id}/comments", h.content.GetComments)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Publish)).Post("/", h.content.PublishContent)
			r.With(middleware.RequirePermission(middleware.Perm_Content_EditOwn)).Put("/{id}", h.content.UpdateContent)
			r.With(middleware.RequirePermission(middleware.Perm_Content_DeleteOwn)).Delete("/{id}", h.content.DeleteContent)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/{id}/comments", h.content.AddComment)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Delete("/{id}/comments/{commentID}", h.content.DeleteComment)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/{id}/flag", h.content.FlagContent)

			r.Post("/{id}/enroll", h.content.EnrollContent)
			r.Post("/{id}/lessons/{lessonID}/complete", h.content.CompleteLesson)

			r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Get("/series/mine", h.content.ListMySeries)
			r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Post("/series", h.content.CreateSeries)
			r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Put("/series/{id}", h.content.UpdateSeries)
			r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Delete("/series/{id}", h.content.DeleteSeries)
			r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Post("/series/{id}/items", h.content.AddSeriesItem)

			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Get("/bookmarks", h.content.GetBookmarks)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Get("/bookmarks/me", h.content.GetBookmarks)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/{id}/bookmark", h.content.BookmarkContent)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Delete("/{id}/bookmark", h.content.UnbookmarkContent)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/{id}/like", h.content.LikeContent)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Delete("/{id}/like", h.content.UnlikeContent)

			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/questions", h.content.AskQuestion)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/questions/{id}/answers", h.content.AnswerQuestion)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Patch("/questions/{id}/answers/{answerID}/accept", h.content.AcceptAnswer)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/questions/{id}/answers/{answerID}/accept", h.content.AcceptAnswer)

			r.Route("/assessments", func(r chi.Router) {
				r.Get("/", h.assessment.ListAssessments)
				r.Get("/{id}", h.assessment.GetAssessment)
				r.Post("/{id}/submit", h.assessment.SubmitAttempt)
				r.Get("/history", h.assessment.ListMyAttempts)
				r.Get("/my-attempts", h.assessment.ListMyAttempts)
			})
		})
	})

	// Skill Assessments & Benchmark Quizzes
	r.Route("/assessments", func(r chi.Router) {
		r.Get("/", h.assessment.ListAssessments)
		r.Get("/{id}", h.assessment.GetAssessment)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.With(middleware.RequirePermission(middleware.Perm_Content_Publish)).Post("/", h.assessment.CreateAssessment)
			r.Post("/{id}/submit", h.assessment.SubmitAttempt)
			r.Get("/my-attempts", h.assessment.ListMyAttempts)
			r.Get("/history", h.assessment.ListMyAttempts)
		})
	})

	// Mentee Goal Kanban & Action Items
	r.Route("/goals/tasks", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Post("/", h.goalTask.CreateTask)
		r.Get("/", h.goalTask.ListTasks)
		r.Patch("/{id}/status", h.goalTask.UpdateTaskStatus)
		r.Post("/{id}/review", h.goalTask.ReviewTask)
		r.Delete("/{id}", h.goalTask.DeleteTask)
	})

	// Async Mentorship & Code/Video Teardowns
	r.Route("/async-reviews", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Post("/", h.asyncTeardown.RequestTeardown)
		r.Get("/", h.asyncTeardown.ListTeardowns)
		r.Get("/{id}", h.asyncTeardown.GetTeardown)
		r.Post("/{id}/deliver", h.asyncTeardown.DeliverTeardown)
		r.Post("/{id}/rate", h.asyncTeardown.RateTeardown)
	})

	// Notifications
	r.With(middleware.AuthRequired).Get("/notifications", h.notif.GetNotifications)
	r.Route("/notifications", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Get("/", h.notif.GetNotifications)
		r.Get("/unread-count", h.notif.GetUnreadCount)
		r.Get("/preferences", h.notif.GetNotificationPreferences)
		r.Put("/preferences", h.notif.UpdateNotificationPreferences)
		r.Patch("/read-all", h.notif.MarkAllAsRead)
		r.Put("/read-all", h.notif.MarkAllAsRead)
		r.Patch("/{id}/read", h.notif.MarkAsRead)
		r.Put("/{id}/read", h.notif.MarkAsRead)
		r.Post("/push/subscribe", h.notif.SubscribePush)
		r.Delete("/push/unsubscribe", h.notif.UnsubscribePush)
	})

	// Verified Digital Certificates & Credentials
	r.Get("/certificates/verify/{hash}", h.notif.VerifyCertificate)
	r.With(middleware.AuthRequired).Get("/certificates/me", h.notif.GetUserCertificates)

	// Ecosystem Integrations & Automation Connectors
	r.With(middleware.AuthRequired).Get("/integrations/connectors", h.notif.GetUserConnectors)
	r.With(middleware.AuthRequired).Post("/integrations/connectors", h.notif.SaveUserConnector)
}
