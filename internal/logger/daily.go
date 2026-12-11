package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	dateFormat = "2006-01-02"
	filePrefix = "app-"
	fileExt    = ".log"
)

// DailyWriter is a thread-safe io.Writer that writes logs to daily rotated files
// (e.g., logs/app-2026-12-11.log) and optionally cleans up files older than retentionDays.
type DailyWriter struct {
	mu            sync.Mutex
	dir           string
	retentionDays int
	currentDate   string
	file          *os.File
	nowFunc       func() time.Time
}

// NewDailyWriter creates a DailyWriter that stores daily log files inside dir.
// If retentionDays > 0, log files older than retentionDays are removed on rotation.
func NewDailyWriter(dir string, retentionDays int) (*DailyWriter, error) {
	if dir == "" {
		dir = "logs"
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory %s: %w", dir, err)
	}

	w := &DailyWriter{
		dir:           dir,
		retentionDays: retentionDays,
		nowFunc:       time.Now,
	}

	if err := w.rotateIfNeeded(); err != nil {
		return nil, err
	}

	return w, nil
}

// Write implements io.Writer and rotates the log file automatically when the date changes.
func (w *DailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.rotateIfNeeded(); err != nil {
		return 0, err
	}

	return w.file.Write(p)
}

// Close closes the underlying active log file.
func (w *DailyWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file != nil {
		err := w.file.Close()
		w.file = nil
		return err
	}
	return nil
}

func (w *DailyWriter) rotateIfNeeded() error {
	today := w.nowFunc().Format(dateFormat)
	if w.file != nil && w.currentDate == today {
		return nil
	}

	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}

	filename := filepath.Join(w.dir, filePrefix+today+fileExt)
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file %s: %w", filename, err)
	}

	w.file = f
	w.currentDate = today

	if w.retentionDays > 0 {
		w.cleanupOldLogs()
	}

	return nil
}

func (w *DailyWriter) cleanupOldLogs() {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}

	cutoff := w.nowFunc().AddDate(0, 0, -w.retentionDays)
	cutoffDate := cutoff.Format(dateFormat)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, filePrefix) || !strings.HasSuffix(name, fileExt) {
			continue
		}

		datePart := strings.TrimSuffix(strings.TrimPrefix(name, filePrefix), fileExt)
		if _, err := time.Parse(dateFormat, datePart); err != nil {
			continue
		}

		if datePart < cutoffDate {
			_ = os.Remove(filepath.Join(w.dir, name))
		}
	}
}
