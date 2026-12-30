package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
)

var (
	ErrInvalidApplicationRequest            = errors.New("invalid application request")
	ErrApplicationRepositoryUnavailable     = errors.New("application repository is unavailable")
	ErrInvalidApplicationRepositoryResponse = errors.New("application repository returned no details")
	ErrStudentNotFound                      = errors.New("student not found")
	ErrCourseNotFound                       = errors.New("course not found")
	ErrRegistrationPaymentNotFound          = errors.New("registration payment not found")
	ErrRegistrationPaymentRequired          = errors.New("registration payment is not paid")
)

// ApplicationRepository persists application decisions.
type ApplicationRepository interface {
	Accept(ctx context.Context, studentID, courseID int) (*ApplicationDetails, error)
	Reject(ctx context.Context, studentID int) (*ApplicationDetails, error)
}

// ApplicationService coordinates application review use cases.
type ApplicationService struct {
	repository ApplicationRepository
}

// ApplicationDetails contains the student and selected-course data used by the
// application workflow and its notifications.
type ApplicationDetails struct {
	StudentName  string
	StudentEmail string
	CourseName   string
	CourseFee    float64
	CourseID     int
}

// AcceptApplicationRequest represents the request for accepting an application.
type AcceptApplicationRequest struct {
	StudentID        int
	SelectedCourseID int
}

// AcceptApplicationResult contains the result of accepting an application.
type AcceptApplicationResult struct {
	StudentName  string
	StudentEmail string
	CourseName   string
	CourseFee    float64
	CourseID     int
}

// RejectApplicationRequest represents the request for rejecting an application.
type RejectApplicationRequest struct {
	StudentID int
}

// RejectApplicationResult contains the result of rejecting an application.
type RejectApplicationResult struct {
	StudentName  string
	StudentEmail string
}

// NewApplicationService constructs the application use case with its persistence
// dependency supplied by the composition root.
func NewApplicationService(repository ApplicationRepository) *ApplicationService {
	return &ApplicationService{repository: repository}
}

// AcceptApplication accepts an application and returns course details.
func (s *ApplicationService) AcceptApplication(ctx context.Context, req AcceptApplicationRequest) (*AcceptApplicationResult, error) {
	if ctx == nil || req.StudentID <= 0 || req.SelectedCourseID <= 0 {
		return nil, fmt.Errorf("%w: context and positive student/course IDs are required", ErrInvalidApplicationRequest)
	}
	if s == nil || s.repository == nil {
		return nil, ErrApplicationRepositoryUnavailable
	}

	details, err := s.repository.Accept(ctx, req.StudentID, req.SelectedCourseID)
	if err != nil {
		return nil, fmt.Errorf("accept application for student %d: %w", req.StudentID, err)
	}
	if details == nil {
		return nil, ErrInvalidApplicationRepositoryResponse
	}

	return &AcceptApplicationResult{
		StudentName:  details.StudentName,
		StudentEmail: details.StudentEmail,
		CourseName:   details.CourseName,
		CourseFee:    details.CourseFee,
		CourseID:     details.CourseID,
	}, nil
}

// RejectApplication rejects an application.
func (s *ApplicationService) RejectApplication(ctx context.Context, req RejectApplicationRequest) (*RejectApplicationResult, error) {
	if ctx == nil || req.StudentID <= 0 {
		return nil, fmt.Errorf("%w: context and a positive student ID are required", ErrInvalidApplicationRequest)
	}
	if s == nil || s.repository == nil {
		return nil, ErrApplicationRepositoryUnavailable
	}

	details, err := s.repository.Reject(ctx, req.StudentID)
	if err != nil {
		return nil, fmt.Errorf("reject application for student %d: %w", req.StudentID, err)
	}
	if details == nil {
		return nil, ErrInvalidApplicationRepositoryResponse
	}

	return &RejectApplicationResult{
		StudentName:  details.StudentName,
		StudentEmail: details.StudentEmail,
	}, nil
}

// PublishApplicationEvent publishes application events to Kafka.
func PublishApplicationEvent(eventType string, studentID int, email, course, status string) {
	go func() {
		event := map[string]interface{}{
			"event":      "application." + eventType,
			"student_id": studentID,
			"email":      email,
			"course":     course,
			"status":     status,
			"timestamp":  time.Now().UTC().Format(time.RFC3339),
		}
		if err := Publish("applications", fmt.Sprintf("student-%d", studentID), event); err != nil {
			log.Printf("Warning: failed to publish application event: %v", err)
		}
	}()
}
