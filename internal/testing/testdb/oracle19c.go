package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	oracle19cDSNEnv   = "GOOSE_TEST_ORACLE19C_DSN"
	oracle19cTestUser = "GOOSE_TEST"
)

// OpenOracle19c connects to a disposable, empty test schema on an existing Oracle 19c
// instance. It skips when not explicitly configured and never falls back to Oracle Free.
func OpenOracle19c(t testing.TB) *sql.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping Oracle 19c integration test in short mode")
	}
	dsn := os.Getenv(oracle19cDSNEnv)
	if dsn == "" {
		t.Skipf("set %s to run against a disposable Oracle 19c test schema", oracle19cDSNEnv)
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "oracle" || !strings.EqualFold(u.User.Username(), oracle19cTestUser) {
		// A URL parse error can contain the full DSN, including credentials.
		t.Fatalf("%s must be an oracle:// URL for the %s test login", oracle19cDSNEnv, oracle19cTestUser)
	}
	db, err := sql.Open("oracle", dsn)
	if err != nil {
		t.Fatalf("could not open Oracle test connection: check %s", oracle19cDSNEnv)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close Oracle test connection: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	const check = `SELECT
		version_full,
		SYS_CONTEXT('USERENV', 'SESSION_USER'),
		SYS_CONTEXT('USERENV', 'CURRENT_SCHEMA'),
		SYS_CONTEXT('USERENV', 'ISDBA'),
		(SELECT COUNT(*) FROM sys.user_objects)
	FROM sys.product_component_version
	WHERE product LIKE 'Oracle Database%' AND version_full IS NOT NULL`
	var version, user, schema, isDBA string
	var objects int
	if err := db.QueryRowContext(ctx, check).Scan(&version, &user, &schema, &isDBA, &objects); err != nil {
		t.Fatalf("could not verify Oracle test connection: %v", err)
	}
	if err := validateOracle19cTarget(version, user, schema, isDBA, objects); err != nil {
		t.Fatal(err)
	}
	t.Logf("verified Oracle Database %s in an empty %s schema", version, oracle19cTestUser)
	return db
}

func validateOracle19cTarget(version, user, schema, isDBA string, objects int) error {
	if !strings.HasPrefix(version, "19.") {
		return fmt.Errorf("expected Oracle Database 19c (19.x), got %q", version)
	}
	if user != oracle19cTestUser || schema != oracle19cTestUser || isDBA != "FALSE" {
		return fmt.Errorf("use a dedicated, non-SYSDBA %s login with its own current schema", oracle19cTestUser)
	}
	if objects != 0 {
		return fmt.Errorf("schema %s is not empty (%d objects); use a fresh disposable schema", oracle19cTestUser, objects)
	}
	return nil
}
