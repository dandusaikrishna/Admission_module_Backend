package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SQLApplicationRepository is the PostgreSQL implementation of
// ApplicationRepository.
type SQLApplicationRepository struct {
	db *sql.DB
}

// NewSQLApplicationRepository creates an application repository backed by db.
func NewSQLApplicationRepository(db *sql.DB) *SQLApplicationRepository {
	return &SQLApplicationRepository{db: db}
}

func (r *SQLApplicationRepository) Accept(ctx context.Context, studentID, courseID int) (*ApplicationDetails, error) {
	if r == nil || r.db == nil {
		return nil, ErrApplicationRepositoryUnavailable
	}

	return inApplicationTransaction(ctx, r.db, "accept", func(tx *sql.Tx) (*ApplicationDetails, error) {
		if err := requirePaidRegistration(ctx, tx, studentID); err != nil {
			return nil, err
		}

		details, err := getStudentDetails(ctx, tx, studentID)
		if err != nil {
			return nil, err
		}

		if err := tx.QueryRowContext(ctx,
			"SELECT name, fee FROM course WHERE id = $1", courseID,
		).Scan(&details.CourseName, &details.CourseFee); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("%w: course ID %d", ErrCourseNotFound, courseID)
			}
			return nil, fmt.Errorf("load course %d: %w", courseID, err)
		}
		details.CourseID = courseID

		if err := updateApplicationStatus(ctx, tx, studentID, "ACCEPTED", &courseID); err != nil {
			return nil, err
		}
		return details, nil
	})
}

func (r *SQLApplicationRepository) Reject(ctx context.Context, studentID int) (*ApplicationDetails, error) {
	if r == nil || r.db == nil {
		return nil, ErrApplicationRepositoryUnavailable
	}

	return inApplicationTransaction(ctx, r.db, "reject", func(tx *sql.Tx) (*ApplicationDetails, error) {
		if err := requirePaidRegistration(ctx, tx, studentID); err != nil {
			return nil, err
		}

		details, err := getStudentDetails(ctx, tx, studentID)
		if err != nil {
			return nil, err
		}
		if err := updateApplicationStatus(ctx, tx, studentID, "REJECTED", nil); err != nil {
			return nil, err
		}
		return details, nil
	})
}

func inApplicationTransaction(
	ctx context.Context,
	db *sql.DB,
	action string,
	run func(*sql.Tx) (*ApplicationDetails, error),
) (*ApplicationDetails, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin %s application transaction: %w", action, err)
	}

	details, err := run(tx)
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			return nil, errors.Join(err, fmt.Errorf("rollback %s application transaction: %w", action, rollbackErr))
		}
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit %s application transaction: %w", action, err)
	}
	return details, nil
}

func requirePaidRegistration(ctx context.Context, tx *sql.Tx, studentID int) error {
	var status string
	err := tx.QueryRowContext(ctx,
		"SELECT status FROM registration_payment WHERE student_id = $1 FOR UPDATE", studentID,
	).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: student ID %d", ErrRegistrationPaymentNotFound, studentID)
	}
	if err != nil {
		return fmt.Errorf("load registration payment for student %d: %w", studentID, err)
	}
	if status != "PAID" {
		return fmt.Errorf("%w: student ID %d has status %q", ErrRegistrationPaymentRequired, studentID, status)
	}
	return nil
}

func getStudentDetails(ctx context.Context, tx *sql.Tx, studentID int) (*ApplicationDetails, error) {
	details := &ApplicationDetails{}
	err := tx.QueryRowContext(ctx,
		"SELECT name, email FROM student_lead WHERE id = $1 FOR UPDATE", studentID,
	).Scan(&details.StudentName, &details.StudentEmail)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: student ID %d", ErrStudentNotFound, studentID)
	}
	if err != nil {
		return nil, fmt.Errorf("load student %d: %w", studentID, err)
	}
	return details, nil
}

func updateApplicationStatus(ctx context.Context, tx *sql.Tx, studentID int, status string, courseID *int) error {
	var result sql.Result
	var err error
	if courseID == nil {
		result, err = tx.ExecContext(ctx,
			"UPDATE student_lead SET application_status = $1 WHERE id = $2", status, studentID)
	} else {
		result, err = tx.ExecContext(ctx,
			"UPDATE student_lead SET application_status = $1, selected_course_id = $2 WHERE id = $3",
			status, *courseID, studentID)
	}
	if err != nil {
		return fmt.Errorf("update application status for student %d: %w", studentID, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check application update for student %d: %w", studentID, err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("%w: student ID %d", ErrStudentNotFound, studentID)
	}
	return nil
}
