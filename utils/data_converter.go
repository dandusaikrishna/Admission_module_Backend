package utils

import (
	"admission-module/models"
	"database/sql"
	"log"
	"strings"
	"time"
)

// leadKey identifies a lead by its normalized email and phone number.
type leadKey struct {
	email string
	phone string
}

// DeduplicateLeads removes duplicate leads based on email and phone.
func DeduplicateLeads(leads []models.Lead) []models.Lead {
	seen := make(map[leadKey]struct{}, len(leads))
	unique := make([]models.Lead, 0, len(leads))

	for _, lead := range leads {
		key := leadIdentity(lead)
		if _, exists := seen[key]; exists {
			continue
		}

		seen[key] = struct{}{}
		unique = append(unique, lead)
	}

	if duplicateCount := len(leads) - len(unique); duplicateCount > 0 {
		log.Printf("Removed %d duplicate leads from collection", duplicateCount)
	}

	return unique
}

// leadIdentity builds a normalized identity for a lead.
func leadIdentity(lead models.Lead) leadKey {
	return leadKey{
		email: strings.ToLower(strings.TrimSpace(lead.Email)),
		phone: strings.TrimSpace(lead.Phone),
	}
}

// ScanLead reads and converts a single lead row from a database query result.
func ScanLead(rows *sql.Rows) (models.Lead, error) {
	var lead models.Lead
	var counsellorID sql.NullInt64
	var registrationPaymentID sql.NullInt64
	var selectedCourseID sql.NullInt64
	var coursePaymentID sql.NullInt64
	var interviewScheduledAt sql.NullTime

	if err := rows.Scan(
		&lead.ID,
		&lead.Name,
		&lead.Email,
		&lead.Phone,
		&lead.Education,
		&lead.LeadSource,
		&counsellorID,
		&lead.MeetLink,
		&lead.ApplicationStatus,
		&registrationPaymentID,
		&selectedCourseID,
		&coursePaymentID,
		&interviewScheduledAt,
		&lead.CreatedAt,
		&lead.UpdatedAt,
	); err != nil {
		return models.Lead{}, err
	}

	lead.CounsellorID = int64Pointer(counsellorID)
	lead.RegistrationPaymentID = intPointer(registrationPaymentID)
	lead.SelectedCourseID = intPointer(selectedCourseID)
	lead.CoursePaymentID = intPointer(coursePaymentID)
	lead.InterviewScheduledAt = timePointer(interviewScheduledAt)

	return lead, nil
}

// int64Pointer returns a pointer when a SQL nullable int64 is valid.
func int64Pointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}

	return &value.Int64
}

// intPointer converts a valid SQL nullable int64 to an integer pointer.
func intPointer(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}

	converted := int(value.Int64)
	return &converted
}

// timePointer returns a pointer when a SQL nullable time is valid.
func timePointer(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}

	converted := value.Time
	return &converted
}

// ConvertLeadsToResponse converts leads to the API response format.
func ConvertLeadsToResponse(leads []models.Lead) []models.LeadResponse {
	responses := make([]models.LeadResponse, len(leads))

	for i := range leads {
		responses[i] = leads[i].ToResponse()
	}

	return responses
}
