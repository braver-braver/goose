package locking_test

import (
	"testing"

	"github.com/braver-braver/goose/v3/internal/testing/testdb"
	"github.com/braver-braver/goose/v3/lock"
	"github.com/stretchr/testify/require"
)

func TestOracle19cSessionLocker(t *testing.T) {
	db := testdb.OpenOracle19c(t)
	// Returning the connection to database/sql must physically disconnect it.
	db.SetMaxIdleConns(0)
	ctx := t.Context()
	owner, err := db.Conn(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = owner.Close() })
	// Reserve another connection before closing the owner. A pooled session
	// could otherwise appear to acquire a lock that it already owns.
	waiter, err := db.Conn(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = waiter.Close() })

	newLocker := func(lockRetries uint64) lock.SessionLocker {
		l, err := lock.NewOracleSessionLocker(
			lock.WithLockID(653294716),
			lock.WithLockTimeout(1, lockRetries),
			lock.WithUnlockTimeout(1, 3),
		)
		require.NoError(t, err)
		return l
	}
	require.NoError(t, newLocker(1).SessionLock(ctx, owner))
	tx, err := owner.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	// The lock remains exclusive across COMMIT, then is released when the
	// owning session disconnects without explicitly unlocking.
	require.ErrorContains(t, newLocker(1).SessionLock(ctx, waiter), "failed to acquire lock")
	require.NoError(t, owner.Close())
	l := newLocker(10)
	require.NoError(t, l.SessionLock(ctx, waiter))
	require.NoError(t, l.SessionUnlock(ctx, waiter))
}
