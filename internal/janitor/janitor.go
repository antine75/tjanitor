// Package janitor plans and applies removal of stale directories.
package janitor

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Entry describes one directory that is old enough to be removed.
type Entry struct {
	Path      string  `json:"path"`
	AgeHours  float64 `json:"age_hours"`
	SizeBytes int64   `json:"size_bytes"`
}

// Options controls how a cleanup plan is built.
type Options struct {
	Root string
	TTL  time.Duration
	Now  time.Time
	Skip func(name string) bool
}

// ErrInvalidRoot is returned when the target path is missing or not a directory.
var ErrInvalidRoot = errors.New("janitor: root must be an existing directory")

// Plan lists directories under opts.Root whose age is at least opts.TTL.
// It never modifies the filesystem.
func Plan(opts Options) ([]Entry, error) {
	if opts.TTL <= 0 {
		return nil, fmt.Errorf("janitor: ttl must be positive, got %s", opts.TTL)
	}
	info, err := os.Lstat(opts.Root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, ErrInvalidRoot
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}

	children, err := os.ReadDir(opts.Root)
	if err != nil {
		return nil, err
	}

	plan := make([]Entry, 0, len(children))
	for _, child := range children {
		if !child.IsDir() {
			continue
		}
		if opts.Skip != nil && opts.Skip(child.Name()) {
			continue
		}
		childInfo, err := child.Info()
		if err != nil {
			continue
		}
		age := now.Sub(childInfo.ModTime())
		if age < opts.TTL {
			continue
		}
		path := filepath.Join(opts.Root, child.Name())
		size, err := dirSize(path)
		if err != nil {
			continue
		}
		plan = append(plan, Entry{
			Path:      path,
			AgeHours:  age.Hours(),
			SizeBytes: size,
		})
	}

	sort.Slice(plan, func(i, j int) bool {
		return plan[i].AgeHours > plan[j].AgeHours
	})
	return plan, nil
}

// Apply removes every directory in the plan and reports how many succeeded.
func Apply(plan []Entry) (int, error) {
	removed := 0
	var firstErr error
	for _, entry := range plan {
		if err := os.RemoveAll(entry.Path); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		removed++
	}
	return removed, firstErr
}

// TotalBytes sums the reported sizes of a plan.
func TotalBytes(plan []Entry) int64 {
	var total int64
	for _, entry := range plan {
		total += entry.SizeBytes
	}
	return total
}

func dirSize(root string) (int64, error) {
	var total int64
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	return total, err
}
