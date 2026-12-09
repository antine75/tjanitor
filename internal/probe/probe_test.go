package probe_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/antine75/tjanitor/internal/probe"
)

func TestHealthyAcceptsSuccessStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	if err := probe.Healthy(context.Background(), server.Client(), server.URL); err != nil {
		t.Fatalf("expected healthy endpoint, got %v", err)
	}
}

func TestHealthyRejectsServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rpc node syncing", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	err := probe.Healthy(context.Background(), server.Client(), server.URL)
	if !errors.Is(err, probe.ErrUnhealthy) {
		t.Fatalf("expected ErrUnhealthy, got %v", err)
	}
}

func TestHealthyRejectsBadURL(t *testing.T) {
	if err := probe.Healthy(context.Background(), http.DefaultClient, "://missing-scheme"); err == nil {
		t.Fatal("expected an error for a malformed url")
	}
}
