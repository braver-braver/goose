package integration

import (
	"testing"
	"testing/fstest"

	"github.com/braver-braver/goose/v3"
	"github.com/braver-braver/goose/v3/database"
	"github.com/braver-braver/goose/v3/internal/testing/testdb"
	"github.com/stretchr/testify/require"
)

func TestOracle19c(t *testing.T) {
	db := testdb.OpenOracle19c(t)
	ctx := t.Context()
	// Match production usage: plain SQL with one DDL statement per migration.
	fsys := fstest.MapFS{
		"00001_table.sql": {Data: []byte(`-- +goose Up
CREATE TABLE goose_test_items (id NUMBER PRIMARY KEY, item VARCHAR2(30) NOT NULL);
-- +goose Down
DROP TABLE goose_test_items PURGE;
`)},
		"00002_data.sql": {Data: []byte(`-- +goose Up
INSERT INTO goose_test_items (id, item) VALUES (42, 'goose');
-- +goose Down
DELETE FROM goose_test_items WHERE id = 42;
`)},
	}
	p, err := goose.NewProvider(database.DialectOracle, db, fsys)
	require.NoError(t, err)

	checkVersion := func(want int64) {
		t.Helper()
		version, err := p.GetDBVersion(ctx)
		require.NoError(t, err)
		require.Equal(t, want, version)
	}
	checkApplied := func() {
		t.Helper()
		checkVersion(2)
		var item string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT item FROM goose_test_items WHERE id = :1`, 42).Scan(&item))
		require.Equal(t, "goose", item, "fixture row persisted")
		results, err := p.Up(ctx)
		require.NoError(t, err)
		require.Empty(t, results, "already applied migrations must not be rerun")
	}
	rollback := func() {
		t.Helper()
		results, err := p.DownTo(ctx, 0)
		require.NoError(t, err)
		require.Len(t, results, 2)
		checkVersion(0)
		var count int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sys.user_tables WHERE table_name = 'GOOSE_TEST_ITEMS'`).Scan(&count))
		require.Zero(t, count, "down migration removed the table")
	}

	results, err := p.Up(ctx)
	require.NoError(t, err)
	require.Len(t, results, 2)
	checkApplied()
	rollback()

	for _, version := range []int64{1, 2} {
		result, err := p.UpByOne(ctx)
		require.NoError(t, err)
		require.Equal(t, version, result.Source.Version)
	}
	checkApplied()
	rollback()

	// Cleanup after success only. The preflight requires an empty disposable
	// schema, so this version table belongs to this run.
	_, err = db.ExecContext(ctx, "DROP TABLE "+goose.DefaultTablename+" PURGE")
	require.NoError(t, err)
	var objects int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sys.user_objects`).Scan(&objects))
	require.Zero(t, objects, "successful run must leave the disposable schema reusable")
}
