package routes

import (
	ws "promentor/internal/communication/delivery/ws"
	"promentor/pkg/middleware"

	"github.com/go-chi/chi/v5"
)

func registerSessionAndCommRoutes(r chi.Router, h *handlers) {
	// Webhook Callbacks
	r.Route("/webhooks", func(r chi.Router) {
		r.Post("/prolead-meet", h.comm.HandleProLeadWebhook)
	})

	// Sessions & Scheduling
	r.Route("/sessions", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_Book)).Post("/", h.session.BookSession)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_Book)).Post("/recurring", h.session.BookRecurringSeries)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/group", h.session.CreateGroupSession)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/group", h.session.ListGroupSessions)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/my", h.session.GetUserSessions)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}", h.session.GetSessionByID)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Patch("/{id}/status", h.session.UpdateSessionStatus)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/reschedule", h.session.RescheduleSession)
		r.Get("/{id}/video-duration", h.comm.GetVideoCallDuration)
		r.Get("/calendar/feed.ics", h.session.GetCalendarFeed)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/calendar.ics", h.session.GetCalendarICS)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/calendar/invite", h.session.GetCalendarInviteLinks)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/recording", h.session.GetSessionRecording)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/calendar/sync", h.session.GetCalendarSyncSettings)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Put("/calendar/sync", h.session.UpdateCalendarSyncSettings)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/ai-copilot/status", h.session.HandleAICopilotStatus)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Post("/ai-copilot/chat", h.session.HandleAICopilotChat)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Post("/{id}/attendance", h.session.RecordSessionAttendance)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Post("/{id}/no-show", h.session.ResolveNoShow)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_JoinGroup)).Post("/{id}/join", h.session.JoinGroupSession)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_JoinGroup)).Delete("/{id}/join", h.session.LeaveGroupSession)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/participants", h.session.GetSessionParticipants)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/prework", h.session.SavePrework)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/prework", h.session.GetPrework)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/goals", h.session.SetGoals)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/goals", h.session.GetGoals)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/goals/{goalID}/score", h.session.ScoreGoal)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/notes", h.session.SaveNote)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Put("/{id}/notes", h.session.SaveNote)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/notes", h.session.GetNotes)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/notes/search", h.session.SearchSessionNotes)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/notes/search", h.session.SearchSessionNotes)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/key-moments", h.session.GetSessionKeyMoments)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/moments", h.session.GetSessionKeyMoments)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/summary.pdf", h.session.GetSessionSummaryPDF)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Post("/{id}/ai-summary", h.session.GenerateAISummary)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/ai-summary/convert-goals", h.session.ConvertAISummaryToGoals)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/quick-feedback", h.session.SubmitQuickFeedback)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/quick-feedback", h.session.GetQuickFeedback)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/feedback", h.session.SubmitQuickFeedback)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/feedback", h.session.GetQuickFeedback)

		r.With(middleware.RequirePermission(middleware.Perm_Trust_SetConsent)).Post("/{id}/recording-consent", h.trust.SetRecordingConsent)
		r.With(middleware.RequirePermission(middleware.Perm_Trust_SetConsent)).Get("/{id}/recording-consent", h.trust.GetRecordingConsent)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/recording", h.session.AttachRecording)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Post("/availability", h.session.SetAvailability)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Put("/availability", h.session.SetAvailability)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Post("/availability/weekly", h.session.SetWeeklyAvailability)
		r.Get("/availability", h.session.GetAvailability)
		r.Get("/availability/full", h.session.GetFullAvailability)
		r.Get("/availability/overrides", h.session.GetAvailabilityOverrides)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Post("/availability/overrides", h.session.AddAvailabilityOverride)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Delete("/availability/overrides/{id}", h.session.DeleteAvailabilityOverride)
		r.Get("/mentors/{mentorID}/availability", h.session.GetAvailability)
		r.Get("/mentors/{mentorID}/availability/overrides", h.session.GetAvailabilityOverrides)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetPolicy), middleware.RequireMentorApproved).Post("/cancellation-policy", h.session.SetCancellationPolicy)
		r.Get("/cancellation-policy/{mentorID}", h.session.GetCancellationPolicy)
		r.Get("/mentors/{mentorID}/cancellation-policy", h.session.GetCancellationPolicy)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/agenda", h.session.SaveAgenda)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/agenda", h.session.GetAgenda)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Patch("/{id}/agenda/{itemID}/complete", h.session.CompleteAgendaItem)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Patch("/{id}/agenda/items/{itemID}", h.session.CompleteAgendaItem)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Put("/{id}/workspace", h.session.SaveWorkspace)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/workspace", h.session.GetWorkspace)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/workspace/run", h.session.ExecuteCodeInWorkspace)

		r.Get("/{id}/ws/workspace", ws.ServeWorkspaceWS)
		r.Get("/{id}/ws/signal", ws.ServeSignalingWS)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/co-mentor", h.retainer.SetCoMentorSplit)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/co-mentor", h.retainer.GetCoMentorSplit)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Put("/{id}/co-mentors", h.retainer.SetCoMentorSplit)
		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/co-mentors", h.retainer.GetCoMentorSplit)

		r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/complete", h.session.CompleteSession)
		r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/{id}/pay", h.payment.ProcessSessionPayment)
	})

	// Mentor Scheduling & Profile Settings
	r.Route("/mentor", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Get("/availability", h.session.GetAvailability)
		r.Get("/availability/full", h.session.GetFullAvailability)
		r.With(middleware.RequireMentorApproved).Post("/availability", h.session.SetAvailability)
		r.With(middleware.RequireMentorApproved).Put("/availability", h.session.SetAvailability)
		r.With(middleware.RequireMentorApproved).Post("/availability/weekly", h.session.SetWeeklyAvailability)
		r.Get("/availability/overrides", h.session.GetAvailabilityOverrides)
		r.With(middleware.RequireMentorApproved).Post("/availability/overrides", h.session.AddAvailabilityOverride)
		r.With(middleware.RequireMentorApproved).Delete("/availability/overrides/{id}", h.session.DeleteAvailabilityOverride)
		r.Get("/cancellation-policy", h.session.GetCancellationPolicy)
		r.With(middleware.RequireMentorApproved).Post("/cancellation-policy", h.session.SetCancellationPolicy)
		r.With(middleware.RequireMentorApproved).Put("/cancellation-policy", h.session.SetCancellationPolicy)
	})

	// Communication & Messaging
	r.Route("/messages", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Get("/{peerID}", h.comm.GetHistory)
		r.Get("/{peerID}/search", h.comm.SearchHistory)
		r.Get("/history", h.comm.GetHistory)
		r.Post("/", h.comm.SendMessage)
		r.Post("/{peerID}/read", h.comm.MarkAsRead)
		r.Patch("/read", h.comm.MarkAsRead)
		r.Post("/reactions/{messageID}", h.comm.AddReaction)
		r.Delete("/reactions/{messageID}/{emoji}", h.comm.RemoveReaction)
		r.Post("/reactions", h.comm.AddReaction)
		r.Delete("/reactions", h.comm.RemoveReaction)
		r.Get("/ws", h.comm.ServeWS)
		r.Post("/attachment", h.comm.UploadAttachment)
		r.Post("/attachments", h.comm.UploadAttachment)
		r.Get("/attachment/{filename}", h.comm.ServeFile)
	})

	// Public File Serving (ServeFile enforces auth for non-avatar files)
	r.Get("/uploads/{filename}", h.comm.ServeFile)

	// Video Rooms
	r.Route("/video", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Get("/room/{sessionID}", h.comm.GenerateVideoRoom)
		r.Get("/room/{sessionID}/duration", h.comm.GetVideoCallDuration)
		r.Get("/room/{sessionID}/metrics", h.comm.GetVideoCallDuration)
	})
}
