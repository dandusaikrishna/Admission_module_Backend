package models

import (
	"testing"
	"time"
)

func TestNewLeadInitializesDomainDefaults(t *testing.T) {
	lead := NewLead("Ada Lovelace", "ada@example.com", "+919876543210", "BTech", LeadSourceWebsite)

	if lead.ApplicationStatus != ApplicationStatusNew {
		t.Fatalf("ApplicationStatus = %q, want %q", lead.ApplicationStatus, ApplicationStatusNew)
	}
	if lead.CreatedAt.IsZero() || lead.UpdatedAt.IsZero() {
		t.Fatal("NewLead should initialize timestamps")
	}
}

func TestNewLeadDefaultsEmptyLeadSource(t *testing.T) {
	lead := NewLead("Ada Lovelace", "ada@example.com", "+919876543210", "BTech", "")

	if lead.LeadSource != LeadSourceWebsite {
		t.Fatalf("LeadSource = %q, want %q", lead.LeadSource, LeadSourceWebsite)
	}
}

func TestLeadToResponseFormatsTimestamps(t *testing.T) {
	interviewAt := time.Date(2026, time.December, 15, 17, 22, 0, 0, time.FixedZone("IST", 5*60*60+30*60))
	createdAt := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)
	lead := Lead{
		ID:                   7,
		CreatedAt:            createdAt,
		UpdatedAt:            createdAt,
		InterviewScheduledAt: &interviewAt,
	}

	response := lead.ToResponse()

	if response.CreatedAt != "2026-12-10T10:00:00Z" {
		t.Fatalf("CreatedAt = %q", response.CreatedAt)
	}
	if response.InterviewScheduledAt == nil || *response.InterviewScheduledAt != "2026-12-15T11:52:00Z" {
		t.Fatalf("InterviewScheduledAt = %v", response.InterviewScheduledAt)
	}
}

func TestLeadToResponseHandlesZeroAndUnassignedValues(t *testing.T) {
	response := (Lead{}).ToResponse()

	if response.CreatedAt != "0001-01-01T00:00:00Z" || response.UpdatedAt != "0001-01-01T00:00:00Z" {
		t.Fatalf("zero timestamps should retain RFC3339 formatting, got %q and %q", response.CreatedAt, response.UpdatedAt)
	}
	if response.InterviewScheduledAt != nil {
		t.Fatalf("nil interview should remain nil")
	}
}

func TestSetDefaultsPreservesExplicitValues(t *testing.T) {
	now := time.Date(2026, time.December, 15, 17, 22, 0, 0, time.UTC)
	lead := Lead{
		LeadSource:        LeadSourceReferral,
		ApplicationStatus: ApplicationStatusPending,
	}

	lead.SetDefaults(now)

	if lead.LeadSource != LeadSourceReferral {
		t.Fatalf("LeadSource = %q", lead.LeadSource)
	}
	if lead.ApplicationStatus != ApplicationStatusPending {
		t.Fatalf("ApplicationStatus = %q", lead.ApplicationStatus)
	}
	if !lead.CreatedAt.Equal(now) || !lead.UpdatedAt.Equal(now) {
		t.Fatal("SetDefaults should initialize timestamps")
	}
}
