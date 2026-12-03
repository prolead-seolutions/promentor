package pdf

import (
	"bytes"
	"testing"
	"time"
)

func TestGenerateInvoicePDF(t *testing.T) {
	data := &InvoiceData{
		InvoiceNumber: "INV-2026-001",
		IssueDate:     time.Now().UTC(),
		IssuerName:    "ProMentor Inc.",
		CustomerName:  "John Doe",
		CustomerEmail: "john@example.com",
		Currency:      "USD",
		Items: []InvoiceItem{
			{
				Description: "1-on-1 Mentorship (System Design)",
				Quantity:    1,
				UnitCents:   12000,
				TotalCents:  12000,
			},
		},
		SubtotalCents: 12000,
		TaxPercent:    10.0,
		TaxCents:      1200,
		TotalCents:    13200,
		PaymentStatus: "PAID",
		TransactionID: "tx_12345678",
	}

	pdfBytes, err := GenerateInvoicePDF(data)
	if err != nil {
		t.Fatalf("unexpected error generating PDF: %v", err)
	}

	if len(pdfBytes) == 0 {
		t.Fatal("expected non-empty PDF bytes")
	}

	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-1.4")) {
		t.Errorf("expected PDF header %%PDF-1.4, got: %s", string(pdfBytes[:8]))
	}

	if !bytes.Contains(pdfBytes, []byte("%%EOF")) {
		t.Error("expected PDF EOF marker")
	}
}
