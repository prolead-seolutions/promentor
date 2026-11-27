package pdf

import (
	"bytes"
	"testing"
	"time"
)

func TestGenerateSessionSummaryPDF(t *testing.T) {
	data := &SessionSummaryReportData{
		SessionID:         "sess-summary-123",
		Topic:             "High-Scale Distributed Systems Architecture",
		SessionDate:       "2026-11-27",
		DurationFormatted: "45m 0s",
		MentorName:        "Alex Rivera",
		MenteeName:        "Sarah Chen",
		Notes:             "Discussed CQRS event-driven architecture and cache invalidation strategies.",
		KeyMoments:        []string{"Evaluated event store consistency models", "Mapped out database partitioning"},
		ActionItems:       []string{"Draft RFC on event store sharding", "Set up local benchmark test"},
		GeneratedAt:       time.Now().UTC(),
	}

	pdfBytes, err := GenerateSessionSummaryPDF(data)
	if err != nil {
		t.Fatalf("unexpected error generating session summary PDF: %v", err)
	}

	if len(pdfBytes) < 300 {
		t.Fatalf("generated PDF too small: %d bytes", len(pdfBytes))
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-1.4")) {
		t.Error("expected PDF to start with %PDF-1.4")
	}
	if !bytes.Contains(pdfBytes, []byte("EOF")) {
		t.Error("expected PDF to end with EOF marker")
	}
}
