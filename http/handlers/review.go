package handlers

import (
	"admission-module/http/response"
	"admission-module/services"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// ApplicationActionHandler handles application accept/reject requests.
func ApplicationActionHandler(appService *services.ApplicationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			response.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		var req struct {
			StudentID        int    `json:"student_id"`
			Status           string `json:"status"`
			SelectedCourseID *int   `json:"selected_course_id,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.ErrorResponse(w, http.StatusBadRequest, "Invalid request format")
			return
		}

		if req.Status != "ACCEPT" && req.Status != "REJECT" && req.Status != "ACCEPTED" && req.Status != "REJECTED" {
			response.ErrorResponse(w, http.StatusBadRequest, "Invalid status. Must be ACCEPT, REJECT, ACCEPTED, or REJECTED")
			return
		}

		// Normalize status values.
		if req.Status == "ACCEPT" {
			req.Status = "ACCEPTED"
		} else if req.Status == "REJECT" {
			req.Status = "REJECTED"
		}

		if req.Status == "ACCEPTED" && req.SelectedCourseID == nil {
			response.ErrorResponse(w, http.StatusBadRequest, "Selected course ID is required for acceptance")
			return
		}

		if req.Status == "ACCEPTED" {
			handleApplicationAcceptance(w, r.Context(), appService, req.StudentID, *req.SelectedCourseID)
		} else {
			handleApplicationRejection(w, r.Context(), appService, req.StudentID)
		}
	}
}

func handleApplicationAcceptance(w http.ResponseWriter, ctx context.Context, appService *services.ApplicationService, studentID, courseID int) {
	result, err := appService.AcceptApplication(ctx, services.AcceptApplicationRequest{
		StudentID:        studentID,
		SelectedCourseID: courseID,
	})
	if err != nil {
		log.Printf("Error accepting application: %v", err)
		writeApplicationError(w, err)
		return
	}

	// Send acceptance email asynchronously via Kafka
	go func() {
		if err := services.SendAcceptanceEmail(result.StudentName, result.StudentEmail, result.CourseName, result.CourseFee); err != nil {
			log.Printf("Warning: failed to queue acceptance email: %v", err)
		}
	}()

	response.SuccessResponse(w, http.StatusOK, "Application accepted successfully", map[string]interface{}{
		"student_id":      studentID,
		"student_name":    result.StudentName,
		"student_email":   result.StudentEmail,
		"selected_course": result.CourseName,
		"course_id":       result.CourseID,
		"course_fee":      result.CourseFee,
		"next_step":       "Please proceed with course fee payment",
		"payment_details": map[string]interface{}{
			"payment_type": "COURSE_FEE",
			"amount":       result.CourseFee,
			"currency":     "INR",
			"course_id":    result.CourseID,
		},
	})
}

func handleApplicationRejection(w http.ResponseWriter, ctx context.Context, appService *services.ApplicationService, studentID int) {
	result, err := appService.RejectApplication(ctx, services.RejectApplicationRequest{
		StudentID: studentID,
	})
	if err != nil {
		log.Printf("Error rejecting application: %v", err)
		writeApplicationError(w, err)
		return
	}

	// Send rejection email asynchronously via Kafka
	go func() {
		if err := services.SendRejectionEmail(result.StudentName, result.StudentEmail); err != nil {
			log.Printf("Warning: failed to queue rejection email: %v", err)
		}
	}()

	response.SuccessResponse(w, http.StatusOK, "Application rejected successfully", map[string]interface{}{
		"student_id":    studentID,
		"student_name":  result.StudentName,
		"student_email": result.StudentEmail,
		"result":        "rejected",
		"notification":  "Rejection email has been sent to the student",
	})
}

func writeApplicationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidApplicationRequest):
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid application request")
	case errors.Is(err, services.ErrRegistrationPaymentNotFound):
		response.ErrorResponse(w, http.StatusBadRequest, "Registration payment record not found. Please complete registration fee payment first")
	case errors.Is(err, services.ErrRegistrationPaymentRequired):
		response.ErrorResponse(w, http.StatusBadRequest, "Application status cannot be updated. Please complete registration fee payment first")
	case errors.Is(err, services.ErrStudentNotFound):
		response.ErrorResponse(w, http.StatusNotFound, "Student not found")
	case errors.Is(err, services.ErrCourseNotFound):
		response.ErrorResponse(w, http.StatusNotFound, "Course not found")
	default:
		response.ErrorResponse(w, http.StatusInternalServerError, "Unable to update application status")
	}
}
