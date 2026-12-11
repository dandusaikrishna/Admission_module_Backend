package services

import (
	"context"
	"errors"
	"testing"
)

type applicationRepositoryStub struct {
	acceptDetails *ApplicationDetails
	rejectDetails *ApplicationDetails
	err           error
	acceptCalls   int
	rejectCalls   int
}

func (s *applicationRepositoryStub) Accept(context.Context, int, int) (*ApplicationDetails, error) {
	s.acceptCalls++
	return s.acceptDetails, s.err
}

func (s *applicationRepositoryStub) Reject(context.Context, int) (*ApplicationDetails, error) {
	s.rejectCalls++
	return s.rejectDetails, s.err
}

func TestAcceptApplicationRejectsInvalidIDsWithoutCallingRepository(t *testing.T) {
	repository := &applicationRepositoryStub{}
	service := NewApplicationService(repository)

	_, err := service.AcceptApplication(context.Background(), AcceptApplicationRequest{
		StudentID:        0,
		SelectedCourseID: 2,
	})
	if !errors.Is(err, ErrInvalidApplicationRequest) {
		t.Fatalf("expected invalid request error, got %v", err)
	}
	if repository.acceptCalls != 0 {
		t.Fatalf("repository called %d times for invalid request", repository.acceptCalls)
	}
}

func TestRejectApplicationPreservesRepositoryErrors(t *testing.T) {
	repositoryErr := ErrStudentNotFound
	service := NewApplicationService(&applicationRepositoryStub{err: repositoryErr})

	_, err := service.RejectApplication(context.Background(), RejectApplicationRequest{StudentID: 7})
	if !errors.Is(err, repositoryErr) {
		t.Fatalf("expected wrapped student-not-found error, got %v", err)
	}
}

func TestAcceptApplicationMapsRepositoryDetails(t *testing.T) {
	repository := &applicationRepositoryStub{acceptDetails: &ApplicationDetails{
		StudentName:  "A Student",
		StudentEmail: "student@example.test",
		CourseName:   "Computer Science",
		CourseFee:    125000,
		CourseID:     3,
	}}
	service := NewApplicationService(repository)

	result, err := service.AcceptApplication(context.Background(), AcceptApplicationRequest{
		StudentID:        7,
		SelectedCourseID: 3,
	})
	if err != nil {
		t.Fatalf("AcceptApplication returned an error: %v", err)
	}
	if result.StudentName != "A Student" || result.CourseID != 3 || result.CourseFee != 125000 {
		t.Fatalf("unexpected result: %+v", result)
	}
}
