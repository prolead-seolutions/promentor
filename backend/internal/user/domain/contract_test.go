package domain

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func jsonFieldNames(t reflect.Type) map[string]bool {
	out := make(map[string]bool)
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		out[name] = true
	}
	return out
}

func TestRegisterRequestContract(t *testing.T) {
	clientPayload := `{
		"first_name": "Ada",
		"last_name": "Lovelace",
		"email": "ada@example.com",
		"password": "StrongPassword123!",
		"role": "mentee",
		"terms_version": "2026.12",
		"terms_accepted_at": "2026-12-15T16:00:00Z"
	}`

	var req RegisterRequest
	dec := json.NewDecoder(bytes.NewBufferString(clientPayload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		t.Fatalf("RegisterRequest rejected client payload: %v", err)
	}

	var raw map[string]any
	_ = json.Unmarshal([]byte(clientPayload), &raw)
	schemaFields := jsonFieldNames(reflect.TypeOf(RegisterRequest{}))
	for k := range schemaFields {
		if _, ok := raw[k]; !ok {
			t.Fatalf("RegisterRequest schema field %q missing from client payload contract", k)
		}
	}
	for k := range raw {
		if !schemaFields[k] {
			t.Fatalf("client payload field %q missing from RegisterRequest schema", k)
		}
	}
}

func TestApplyMentorRequestContract(t *testing.T) {
	clientPayload := `{
		"motivation": "Share architecture experience",
		"experience_summary": "Principal Engineer",
		"linkedin_url": "https://linkedin.com/in/ada",
		"resume_url": "kyc_123.pdf",
		"kyc_document_id": "kyc_123.pdf",
		"current_role": "Principal Engineer",
		"company": "Analytical Engines",
		"reference_contact": "Charles Babbage",
		"hourly_rate_cents": 15000,
		"min_notice": "24 hours",
		"weekly_commitment": "3 blocks",
		"payout_account": "ada@example.com",
		"mentoring_areas": "System Design, Leadership",
		"mentoring_style": "Hands-on"
	}`

	var req ApplyMentorRequest
	dec := json.NewDecoder(bytes.NewBufferString(clientPayload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		t.Fatalf("ApplyMentorRequest rejected client payload: %v", err)
	}

	var raw map[string]any
	_ = json.Unmarshal([]byte(clientPayload), &raw)
	schemaFields := jsonFieldNames(reflect.TypeOf(ApplyMentorRequest{}))
	for k := range schemaFields {
		if _, ok := raw[k]; !ok {
			t.Fatalf("ApplyMentorRequest schema field %q missing from client payload contract", k)
		}
	}
	for k := range raw {
		if !schemaFields[k] {
			t.Fatalf("client payload field %q missing from ApplyMentorRequest schema", k)
		}
	}
}
