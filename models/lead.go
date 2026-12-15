package models

import (
	"time"
)

const (
	ApplicationStatusNew      = "NEW"
	ApplicationStatusPending  = "PENDING"
	ApplicationStatusAccepted = "ACCEPTED"
	ApplicationStatusRejected = "REJECTED"

	LeadSourceWebsite  = "website"
	LeadSourceReferral = "referral"
	LeadSourceCampaign = "campaign"
)

// Lead represents a student lead
type Lead struct {
	ID                    int        `json:"id"`
	Name                  string     `json:"name"`
	Email                 string     `json:"email"`
	Phone                 string     `json:"phone"`
	Education             string     `json:"education"`
	LeadSource            string     `json:"lead_source"`
	CounsellorID          *int64     `json:"counsellor_id,omitempty"`
	MeetLink              string     `json:"meet_link"`
	ApplicationStatus     string     `json:"application_status"`
	RegistrationPaymentID *int       `json:"registration_payment_id,omitempty"`
	SelectedCourseID      *int       `json:"selected_course_id,omitempty"`
	CoursePaymentID       *int       `json:"course_payment_id,omitempty"`
	InterviewScheduledAt  *time.Time `json:"interview_scheduled_at,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// NewLead creates a lead with its initial application state and timestamps.
func NewLead(name, email, phone, education, leadSource string) Lead {
	now := time.Now().UTC()
	lead := Lead{
		Name:              name,
		Email:             email,
		Phone:             phone,
		Education:         education,
		LeadSource:        leadSource,
		ApplicationStatus: ApplicationStatusNew,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	lead.SetDefaults(now)
	return lead
}

// SetDefaults applies domain defaults and initializes timestamps when absent.
func (l *Lead) SetDefaults(now time.Time) {
	if l.LeadSource == "" {
		l.LeadSource = LeadSourceWebsite
	}
	if l.ApplicationStatus == "" {
		l.ApplicationStatus = ApplicationStatusNew
	}
	if l.CreatedAt.IsZero() {
		l.CreatedAt = now.UTC()
	}
	if l.UpdatedAt.IsZero() {
		l.UpdatedAt = now.UTC()
	}
}

// Touch updates the lead's modification timestamp.
func (l *Lead) Touch(now time.Time) {
	l.UpdatedAt = now.UTC()
}

// HasCounsellor reports whether the lead has an assigned counselor.
func (l Lead) HasCounsellor() bool {
	return l.CounsellorID != nil && *l.CounsellorID > 0
}

// LeadResponse is the structured response for API responses
type LeadResponse struct {
	ID                   int     `json:"id"`
	Name                 string  `json:"name"`
	Email                string  `json:"email"`
	Phone                string  `json:"phone"`
	Education            string  `json:"education"`
	LeadSource           string  `json:"lead_source"`
	CounselorName        string  `json:"counselor_name"`
	CounselorEmail       string  `json:"counselor_email"`
	CounselorPhone       string  `json:"counselor_phone"`
	MeetLink             string  `json:"meet_link"`
	ApplicationStatus    string  `json:"application_status"`
	SelectedCourseID     *int    `json:"selected_course_id,omitempty"`
	InterviewScheduledAt *string `json:"interview_scheduled_at,omitempty"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}

// SetCounsellorDetails adds counselor information to a lead API response.
func (r *LeadResponse) SetCounsellorDetails(name, email, phone string) {
	r.CounselorName = name
	r.CounselorEmail = email
	r.CounselorPhone = phone
}

// ToResponse converts Lead to LeadResponse with formatted timestamps
func (l Lead) ToResponse() LeadResponse {
	var scheduledAt *string
	if l.InterviewScheduledAt != nil {
		formatted := formatTimestamp(*l.InterviewScheduledAt)
		scheduledAt = &formatted
	}

	return LeadResponse{
		ID:                   l.ID,
		Name:                 l.Name,
		Email:                l.Email,
		Phone:                l.Phone,
		Education:            l.Education,
		LeadSource:           l.LeadSource,
		CounselorName:        "", // Will be populated by handler
		CounselorEmail:       "", // Will be populated by handler
		CounselorPhone:       "", // Will be populated by handler
		MeetLink:             l.MeetLink,
		ApplicationStatus:    l.ApplicationStatus,
		SelectedCourseID:     l.SelectedCourseID,
		InterviewScheduledAt: scheduledAt,
		CreatedAt:            formatTimestamp(l.CreatedAt),
		UpdatedAt:            formatTimestamp(l.UpdatedAt),
	}
}

func formatTimestamp(timestamp time.Time) string {
	return timestamp.UTC().Format(time.RFC3339)
}
