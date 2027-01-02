package db

import (
	"admission-module/config"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() error {
	connStr, err := config.GetDBConnString()
	if err != nil {
		return err
	}

	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(10)
	DB.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err = DB.PingContext(ctx); err != nil {
		_ = DB.Close()
		DB = nil
		return fmt.Errorf("error connecting to database: %w", err)
	}

	if err := createTables(); err != nil {
		_ = DB.Close()
		DB = nil
		return fmt.Errorf("error creating tables: %w", err)
	}
	return nil
}

func createTables() error {
	counselorTable := `
	CREATE TABLE IF NOT EXISTS counselor (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL,
		phone VARCHAR(20),
		assigned_count INTEGER DEFAULT 0,
		max_capacity INTEGER DEFAULT 10,
		is_referral_enabled BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	courseTable := `
	CREATE TABLE IF NOT EXISTS course (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		fee NUMERIC(10, 2) NOT NULL,
		duration VARCHAR(100),
		is_active INTEGER DEFAULT 1,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// Renamed: leads -> student_lead
	leadTable := `
	CREATE TABLE IF NOT EXISTS student_lead (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL,
		phone VARCHAR(20) NOT NULL,
		education VARCHAR(255),
		lead_source VARCHAR(100),
		counselor_id INTEGER,
		registration_fee_status VARCHAR(50) DEFAULT 'PENDING',
		course_fee_status VARCHAR(50) DEFAULT 'PENDING',
		meet_link TEXT,
		application_status VARCHAR(50) DEFAULT 'NEW',
		registration_payment_id INTEGER,
		selected_course_id INTEGER,
		course_payment_id INTEGER,
		interview_scheduled_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

		CONSTRAINT fk_counselor
			FOREIGN KEY (counselor_id)
			REFERENCES counselor(id)
			ON DELETE SET NULL,
		CONSTRAINT fk_selected_course
			FOREIGN KEY (selected_course_id)
			REFERENCES course(id)
			ON DELETE SET NULL
	);`

	// Registration fee payment table
	registrationPaymentTable := `
	CREATE TABLE IF NOT EXISTS registration_payment (
		id SERIAL PRIMARY KEY,
		student_id INTEGER NOT NULL UNIQUE,
		amount NUMERIC(10, 2) NOT NULL,
		status VARCHAR(50) DEFAULT 'PENDING',
		order_id VARCHAR(255) UNIQUE,
		payment_id VARCHAR(255),
		razorpay_sign TEXT,
		error_message TEXT,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

		CONSTRAINT fk_student_reg_payment
			FOREIGN KEY (student_id)
			REFERENCES student_lead(id)
			ON DELETE CASCADE
	);`

	// Course fee payment table
	coursePaymentTable := `
	CREATE TABLE IF NOT EXISTS course_payment (
		id SERIAL PRIMARY KEY,
		student_id INTEGER NOT NULL,
		course_id INTEGER NOT NULL,
		amount NUMERIC(10, 2) NOT NULL,
		status VARCHAR(50) DEFAULT 'PENDING',
		order_id VARCHAR(255) UNIQUE,
		payment_id VARCHAR(255),
		razorpay_sign TEXT,
		error_message TEXT,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

		CONSTRAINT fk_student_course_payment
			FOREIGN KEY (student_id)
			REFERENCES student_lead(id)
			ON DELETE CASCADE,
		CONSTRAINT fk_course_payment_course
			FOREIGN KEY (course_id)
			REFERENCES course(id)
			ON DELETE CASCADE,
		CONSTRAINT unique_student_course
			UNIQUE(student_id, course_id)
	);`

	// Razorpay webhook logs table
	_ = `
	CREATE TABLE IF NOT EXISTS razorpay_webhook_logs (
		id BIGSERIAL PRIMARY KEY,
		webhook_id VARCHAR(255) UNIQUE NOT NULL,
		event_type VARCHAR(100) NOT NULL,
		order_id VARCHAR(255),
		payment_id VARCHAR(255),
		student_id INTEGER,
		amount_paise BIGINT,
		currency VARCHAR(10),
		status VARCHAR(50),
		payload JSONB NOT NULL,
		signature VARCHAR(255),
		signature_valid BOOLEAN,
		processing_status VARCHAR(50) DEFAULT 'PENDING',
		processed_at TIMESTAMP,
		error_message TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// Razorpay webhooks table
	_ = `
	CREATE TABLE IF NOT EXISTS razorpay_webhooks (
		id SERIAL PRIMARY KEY,
		webhook_id VARCHAR(255) UNIQUE NOT NULL,
		event_type VARCHAR(100) NOT NULL,
		payload JSONB NOT NULL,
		status VARCHAR(50) DEFAULT 'RECEIVED',
		processed_at TIMESTAMP,
		error_message TEXT,
		retry_count INTEGER DEFAULT 0,
		signature_valid BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// Create counselor table first (referenced by student_lead)
	if _, err := DB.Exec(counselorTable); err != nil {
		return fmt.Errorf("error creating counselor table: %w", err)
	}

	// Create course table
	if _, err := DB.Exec(courseTable); err != nil {
		return fmt.Errorf("error creating course table: %w", err)
	}
	// Create student_lead table
	if _, err := DB.Exec(leadTable); err != nil {
		return fmt.Errorf("error creating student_lead table: %w", err)
	}

	// Create registration_payment table
	if _, err := DB.Exec(registrationPaymentTable); err != nil {
		return fmt.Errorf("error creating registration_payment table: %w", err)
	}

	// Create course_payment table
	if _, err := DB.Exec(coursePaymentTable); err != nil {
		return fmt.Errorf("error creating course_payment table: %w", err)
	}

	// DLQ messages table for Dead Letter Queue
	dlqTable := `
	CREATE TABLE IF NOT EXISTS dlq_messages (
		id SERIAL PRIMARY KEY,
		message_id UUID UNIQUE,
		topic VARCHAR(255) NOT NULL,
		key TEXT,
		value JSONB NOT NULL,
		error_message TEXT,
		retry_count INT DEFAULT 0,
		max_retries INT DEFAULT 3,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		last_retry_at TIMESTAMP,
		resolved BOOLEAN DEFAULT FALSE,
		resolved_at TIMESTAMP,
		notes TEXT
	);`

	if _, err := DB.Exec(dlqTable); err != nil {
		return fmt.Errorf("error creating dlq_messages table: %w", err)
	}

	// Apply schema migrations
	if err := applyMigrations(); err != nil {
		return fmt.Errorf("error applying migrations: %w", err)
	}

	// Insert default dummy data only in non-production environments.
	if err := insertDefaultData(); err != nil {
		return fmt.Errorf("error inserting default data: %w", err)
	}

	return nil
}

func applyMigrations() error {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		return fmt.Errorf("could not resolve migration source path")
	}
	migrationPath := filepath.Join(filepath.Dir(sourceFile), "migrations", "001_complete_schema.sql")

	migrationSQL, err := os.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", migrationPath, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if _, err := tx.ExecContext(ctx, string(migrationSQL)); err != nil {
		return fmt.Errorf("execute migration: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	return nil
}

func insertDefaultData() error {
	if config.AppConfig.Environment == "production" {
		return nil
	}

	now := time.Now()
	tx, err := DB.Begin()
	if err != nil {
		return fmt.Errorf("begin default data transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	// Check if counselors exist
	var counselorCount int
	err = tx.QueryRow("SELECT COUNT(*) FROM counselor").Scan(&counselorCount)
	if err != nil {
		return fmt.Errorf("error checking counselor count: %w", err)
	}

	if counselorCount == 0 {
		counselors := []struct {
			name, email, phone string
			maxCapacity        int
			referralEnabled    bool
		}{
			{"Dr. Rishi Kumar", "rishi@university.edu", "+919876543210", 15, true},
			{"Prof. Priya Sharma", "priya@university.edu", "+919876543211", 15, false},
			{"Ms. Anjali Verma", "anjali@university.edu", "+919876543212", 12, true},
		}

		for _, counselor := range counselors {
			if _, err := tx.Exec(`
				INSERT INTO counselor
					(name, email, phone, assigned_count, max_capacity, is_referral_enabled, created_at, updated_at)
				VALUES ($1, $2, $3, 0, $4, $5, $6, $6)`,
				counselor.name, counselor.email, counselor.phone, counselor.maxCapacity,
				counselor.referralEnabled, now); err != nil {
				return fmt.Errorf("insert default counselor %q: %w", counselor.name, err)
			}
		}
	}

	// Check if courses exist
	var courseCount int
	err = tx.QueryRow("SELECT COUNT(*) FROM course").Scan(&courseCount)
	if err != nil {
		return fmt.Errorf("error checking course count: %w", err)
	}

	if courseCount == 0 {
		courses := []struct {
			name, description, duration string
			fee                         float64
		}{
			{"B.Tech Computer Science", "Bachelor of Technology in Computer Science - 4 year program covering programming, databases, and software development", "4 Years", 125000.00},
			{"M.Tech Information Technology", "Master of Technology in IT - 2 year advanced program with specializations in AI, Cloud Computing", "2 Years", 75000.00},
			{"MBA Business Administration", "Master of Business Administration - 2 year program focusing on management, finance, and entrepreneurship", "2 Years", 200000.00},
			{"B.S Electronics Engineering", "Bachelor of Science in Electronics Engineering - 4 year program with focus on circuit design and embedded systems", "4 Years", 110000.00},
			{"Diploma Data Science", "Diploma in Data Science - 1 year intensive program covering analytics, machine learning, and big data", "1 Year", 50000.00},
		}

		for _, course := range courses {
			if _, err := tx.Exec(`
				INSERT INTO course
					(name, description, fee, duration, is_active, created_at, updated_at)
				VALUES ($1, $2, $3, $4, 1, $5, $5)`,
				course.name, course.description, course.fee, course.duration, now); err != nil {
				return fmt.Errorf("insert default course %q: %w", course.name, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit default data: %w", err)
	}
	return nil
}
