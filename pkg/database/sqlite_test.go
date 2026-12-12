package database

import (
	"path/filepath"
	"testing"

	"github.com/fsouza/slognil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteDSN(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
		want string
	}{
		{
			name: "plain path",
			dsn:  "./database.db",
			want: "./database.db?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)",
		},
		{
			name: "existing query string",
			dsn:  "./database.db?cache=shared",
			want: "./database.db?cache=shared&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)",
		},
		{
			name: "in-memory",
			dsn:  ":memory:",
			want: ":memory:",
		},
		{
			name: "in-memory URI",
			dsn:  "file::memory:?cache=shared",
			want: "file::memory:?cache=shared",
		},
		{
			name: "explicit pragma",
			dsn:  "./database.db?_pragma=busy_timeout(5000)",
			want: "./database.db?_pragma=busy_timeout(5000)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, withSQLitePragmas(tt.dsn))
		})
	}
}

func TestSQLiteConnectionPragmas(t *testing.T) {
	db, err := Connect("sqlite", filepath.Join(t.TempDir(), "test.db"), false, slognil.NewLogger())
	require.NoError(t, err)

	var journalMode string
	require.NoError(t, db.Raw("PRAGMA journal_mode").Scan(&journalMode).Error)
	assert.Equal(t, "wal", journalMode)

	var busyTimeout int
	require.NoError(t, db.Raw("PRAGMA busy_timeout").Scan(&busyTimeout).Error)
	assert.Equal(t, 10000, busyTimeout)
}
