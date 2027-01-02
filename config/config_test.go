package config

import "testing"

func TestGetDBConnStringRequiresPassword(t *testing.T) {
	AppConfig = Config{}

	if _, err := GetDBConnString(); err == nil {
		t.Fatal("expected DB_PASSWORD validation error")
	}
}

func TestGetDBConnStringRejectsInsecureProductionTLS(t *testing.T) {
	AppConfig = Config{
		DBHost:      "db.example.com",
		DBPort:      "5432",
		DBUser:      "app",
		DBPassword:  "secret",
		DBName:      "admissions",
		DBSSLMode:   "require",
		Environment: "production",
	}

	if _, err := GetDBConnString(); err == nil {
		t.Fatal("expected insecure production TLS validation error")
	}
}

func TestGetDBConnStringAllowsVerifiedTLS(t *testing.T) {
	AppConfig = Config{
		DBHost:        "db.example.com",
		DBPort:        "5432",
		DBUser:        "app",
		DBPassword:    "secret",
		DBName:        "admissions",
		DBSSLMode:     "verify-full",
		DBSSLRootCert: "/etc/ssl/certs/postgres-ca.pem",
		Environment:   "production",
	}

	dsn, err := GetDBConnString()
	if err != nil {
		t.Fatalf("GetDBConnString() error = %v", err)
	}
	if dsn == "" {
		t.Fatal("expected a PostgreSQL DSN")
	}
}
