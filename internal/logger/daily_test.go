package logger

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDailyWriter_CreatesAndRotatesByDate(t *testing.T) {
	tmpDir := t.TempDir()
	current := time.Date(2026, 12, 11, 10, 0, 0, 0, time.Local)

	w, err := NewDailyWriter(tmpDir, 30)
	require.NoError(t, err)
	defer func() { _ = w.Close() }()

	w.nowFunc = func() time.Time { return current }
	// Force re-evaluation for mocked date
	w.mu.Lock()
	require.NoError(t, w.rotateIfNeeded())
	w.mu.Unlock()

	_, err = w.Write([]byte("day 1 log\n"))
	require.NoError(t, err)

	day1File := filepath.Join(tmpDir, "app-2026-12-11.log")
	content1, err := os.ReadFile(day1File)
	require.NoError(t, err)
	assert.Equal(t, "day 1 log\n", string(content1))

	// Advance to next day
	current = current.AddDate(0, 0, 1)
	_, err = w.Write([]byte("day 2 log\n"))
	require.NoError(t, err)

	day2File := filepath.Join(tmpDir, "app-2026-12-12.log")
	content2, err := os.ReadFile(day2File)
	require.NoError(t, err)
	assert.Equal(t, "day 2 log\n", string(content2))
}

func TestDailyWriter_RetentionCleanup(t *testing.T) {
	tmpDir := t.TempDir()

	oldFile := filepath.Join(tmpDir, "app-2026-11-01.log")
	recentFile := filepath.Join(tmpDir, "app-2026-12-10.log")
	nonLogFile := filepath.Join(tmpDir, ".gitkeep")

	require.NoError(t, os.WriteFile(oldFile, []byte("old"), 0644))
	require.NoError(t, os.WriteFile(recentFile, []byte("recent"), 0644))
	require.NoError(t, os.WriteFile(nonLogFile, []byte(""), 0644))

	current := time.Date(2026, 12, 11, 10, 0, 0, 0, time.Local)
	w := &DailyWriter{
		dir:           tmpDir,
		retentionDays: 7,
		nowFunc:       func() time.Time { return current },
	}
	defer func() { _ = w.Close() }()

	w.mu.Lock()
	err := w.rotateIfNeeded()
	w.mu.Unlock()
	require.NoError(t, err)

	assert.NoFileExists(t, oldFile)
	assert.FileExists(t, recentFile)
	assert.FileExists(t, nonLogFile)
}
