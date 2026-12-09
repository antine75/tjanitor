package janitor_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/antine75/tjanitor/internal/janitor"
)

func makeDir(t *testing.T, root, name string, age time.Duration) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(path, "cache"), 0o755); err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	stamp := time.Now().Add(-age)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatalf("set mtime on %s: %v", path, err)
	}
	return path
}

func TestPlanSelectsExpiredDirectories(t *testing.T) {
	root := t.TempDir()
	old := makeDir(t, root, "run-8821", 48*time.Hour)
	makeDir(t, root, "run-8830", time.Hour)

	plan, err := janitor.Plan(janitor.Options{Root: root, TTL: 24 * time.Hour})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(plan) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(plan))
	}
	if plan[0].Path != old {
		t.Fatalf("expected %s, got %s", old, plan[0].Path)
	}
	if plan[0].AgeHours < 47 {
		t.Fatalf("unexpected age: %.1f", plan[0].AgeHours)
	}
}

func TestPlanLeavesFilesystemUntouched(t *testing.T) {
	root := t.TempDir()
	old := makeDir(t, root, "run-8821", 72*time.Hour)

	if _, err := janitor.Plan(janitor.Options{Root: root, TTL: time.Hour}); err != nil {
		t.Fatalf("plan: %v", err)
	}
	if _, err := os.Stat(old); err != nil {
		t.Fatalf("plan should not remove anything: %v", err)
	}
}

func TestApplyRemovesPlannedDirectories(t *testing.T) {
	root := t.TempDir()
	old := makeDir(t, root, "run-8821", 72*time.Hour)

	plan, err := janitor.Plan(janitor.Options{Root: root, TTL: time.Hour})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	removed, err := janitor.Apply(plan)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if removed != 1 {
		t.Fatalf("expected 1 removal, got %d", removed)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected directory to be gone, got %v", err)
	}
}

func TestSkipFilterExcludesNames(t *testing.T) {
	root := t.TempDir()
	makeDir(t, root, "keep-me", 72*time.Hour)
	makeDir(t, root, "drop-me", 72*time.Hour)

	plan, err := janitor.Plan(janitor.Options{
		Root: root,
		TTL:  time.Hour,
		Skip: func(name string) bool { return name == "keep-me" },
	})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(plan) != 1 || filepath.Base(plan[0].Path) != "drop-me" {
		t.Fatalf("unexpected plan: %+v", plan)
	}
}

func TestPlanRejectsBadInput(t *testing.T) {
	root := t.TempDir()
	if _, err := janitor.Plan(janitor.Options{Root: root, TTL: 0}); err == nil {
		t.Fatal("expected error for zero ttl")
	}

	file := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(file, []byte("hi"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if _, err := janitor.Plan(janitor.Options{Root: file, TTL: time.Hour}); !errors.Is(err, janitor.ErrInvalidRoot) {
		t.Fatalf("expected ErrInvalidRoot, got %v", err)
	}
}

func TestTotalBytesSumsPlan(t *testing.T) {
	plan := []janitor.Entry{{SizeBytes: 10}, {SizeBytes: 32}}
	if got := janitor.TotalBytes(plan); got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
}
