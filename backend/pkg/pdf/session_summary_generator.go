package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"
)

// SessionSummaryReportData holds mentorship session data for PDF rendering.
type SessionSummaryReportData struct {
	SessionID         string    `json:"session_id"`
	Topic             string    `json:"topic"`
	SessionDate       string    `json:"session_date"`
	DurationFormatted string    `json:"duration_formatted"`
	MentorName        string    `json:"mentor_name"`
	MenteeName        string    `json:"mentee_name"`
	Notes             string    `json:"notes"`
	KeyMoments        []string  `json:"key_moments"`
	ActionItems       []string  `json:"action_items"`
	GeneratedAt       time.Time `json:"generated_at"`
}

// GenerateSessionSummaryPDF creates a branded mentorship session summary report.
func GenerateSessionSummaryPDF(data *SessionSummaryReportData) ([]byte, error) {
	var buf bytes.Buffer
	var content bytes.Buffer

	content.WriteString("BT\n")
	content.WriteString("/F1 18 Tf\n")
	content.WriteString("50 760 Td\n")
	content.WriteString("(PROMENTOR | EXECUTIVE MENTORSHIP SUMMARY) Tj\n")

	content.WriteString("/F1 10 Tf\n")
	content.WriteString("0 -22 Td\n")
	topic := data.Topic
	if topic == "" {
		topic = "Mentorship & Strategy Review"
	}
	content.WriteString(fmt.Sprintf("(Topic: %s) Tj\n", escapePDF(truncate(topic, 60))))

	content.WriteString("0 -15 Td\n")
	content.WriteString(fmt.Sprintf("(Session ID: %s | Date: %s | Duration: %s) Tj\n", data.SessionID, data.SessionDate, data.DurationFormatted))

	content.WriteString("0 -15 Td\n")
	content.WriteString(fmt.Sprintf("(Mentor: %s | Mentee: %s) Tj\n", escapePDF(data.MentorName), escapePDF(data.MenteeName)))

	content.WriteString("0 -20 Td\n")
	content.WriteString("/F1 10 Tf\n")
	content.WriteString("(------------------------------------------------------------------------------------------------) Tj\n")

	content.WriteString("0 -20 Td\n")
	content.WriteString("/F1 12 Tf\n")
	content.WriteString("(KEY SESSION MOMENTS & HIGHLIGHTS:) Tj\n")
	content.WriteString("/F1 9 Tf\n")

	if len(data.KeyMoments) == 0 {
		content.WriteString("0 -15 Td\n")
		content.WriteString("(  - Architecture and leadership roadmap review completed.) Tj\n")
	} else {
		for _, m := range data.KeyMoments {
			content.WriteString("0 -15 Td\n")
			content.WriteString(fmt.Sprintf("(  * %s) Tj\n", escapePDF(truncate(m, 75))))
		}
	}

	content.WriteString("0 -25 Td\n")
	content.WriteString("/F1 12 Tf\n")
	content.WriteString("(AGREED ACTION ITEMS & NEXT STEPS:) Tj\n")
	content.WriteString("/F1 9 Tf\n")

	if len(data.ActionItems) == 0 {
		content.WriteString("0 -15 Td\n")
		content.WriteString("(  [ ] Execute milestones discussed during call and review on Kanban.) Tj\n")
	} else {
		for _, a := range data.ActionItems {
			content.WriteString("0 -15 Td\n")
			content.WriteString(fmt.Sprintf("(  [ ] %s) Tj\n", escapePDF(truncate(a, 75))))
		}
	}

	if data.Notes != "" {
		content.WriteString("0 -25 Td\n")
		content.WriteString("/F1 12 Tf\n")
		content.WriteString("(SESSION NOTES:) Tj\n")
		content.WriteString("/F1 9 Tf\n")

		noteLines := strings.Split(data.Notes, "\n")
		maxLines := 6
		if len(noteLines) < maxLines {
			maxLines = len(noteLines)
		}
		for i := 0; i < maxLines; i++ {
			line := strings.TrimSpace(noteLines[i])
			if line != "" {
				content.WriteString("0 -14 Td\n")
				content.WriteString(fmt.Sprintf("(%s) Tj\n", escapePDF(truncate(line, 80))))
			}
		}
	}

	content.WriteString("0 -40 Td\n")
	content.WriteString("/F1 8 Tf\n")
	content.WriteString(fmt.Sprintf("(Generated on %s by ProMentor Platform. All rights reserved.) Tj\n", data.GeneratedAt.Format("2006-01-02 15:04:05 UTC")))

	content.WriteString("ET\n")

	streamBytes := content.Bytes()
	offsets := make([]int, 5)

	buf.WriteString("%PDF-1.4\n")
	offsets[0] = buf.Len()
	buf.WriteString("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	offsets[1] = buf.Len()
	buf.WriteString("2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n")
	offsets[2] = buf.Len()
	buf.WriteString(fmt.Sprintf("3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Courier >> >> >> >>\nendobj\n"))
	offsets[3] = buf.Len()
	buf.WriteString(fmt.Sprintf("4 0 obj\n<< /Length %d >>\nstream\n", len(streamBytes)))
	buf.Write(streamBytes)
	buf.WriteString("\nendstream\nendobj\n")

	xrefOffset := buf.Len()
	buf.WriteString("xref\n0 5\n")
	buf.WriteString("0000000000 65535 f \n")
	for i := 0; i < 4; i++ {
		buf.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	buf.WriteString("trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n")
	buf.WriteString(fmt.Sprintf("%d\n%%%%EOF\n", xrefOffset))

	return buf.Bytes(), nil
}
