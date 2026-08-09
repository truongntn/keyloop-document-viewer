package service_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/truongntn/keyloop-document-viewer/internal/domain"
	"github.com/truongntn/keyloop-document-viewer/internal/service"
)

type fakeClient struct {
	docs  []domain.Document
	err   error
	delay time.Duration
	calls *atomic.Int32
}

func (f *fakeClient) GetDocuments(ctx context.Context, _ string) ([]domain.Document, error) {
	if f.calls != nil {
		f.calls.Add(1)
	}
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return f.docs, f.err
}

type memoryRepo struct {
	mu      sync.Mutex
	records []domain.SearchRecord
}

func (m *memoryRepo) SaveSearch(_ context.Context, record domain.SearchRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records = append(m.records, record)
	return nil
}

func TestGetDocumentsAggregatesInParallel(t *testing.T) {
	t.Parallel()

	calls := &atomic.Int32{}
	older := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := older.Add(24 * time.Hour)

	svc := &service.Service{
		Sales: &fakeClient{
			docs:  []domain.Document{{ID: "s1", Name: "Sales", Source: "sales-system", CreatedAt: newer}},
			delay: 120 * time.Millisecond,
			calls: calls,
		},
		Service: &fakeClient{
			docs:  []domain.Document{{ID: "v1", Name: "Service", Source: "service-system", CreatedAt: older}},
			delay: 120 * time.Millisecond,
			calls: calls,
		},
		Repo: &memoryRepo{},
	}

	start := time.Now()
	got := svc.GetDocuments(context.Background(), "WVWZZZ1JZXW000001")
	elapsed := time.Since(start)

	if elapsed > 200*time.Millisecond {
		t.Fatalf("expected parallel fan-out, elapsed=%v", elapsed)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls=%d", calls.Load())
	}
	if len(got.Documents) != 2 {
		t.Fatalf("documents=%d", len(got.Documents))
	}
	if got.Documents[0].ID != "v1" {
		t.Fatalf("expected chronological sort, first=%s", got.Documents[0].ID)
	}
	if got.Sources["sales"].Status != "success" || got.Sources["service"].Status != "success" {
		t.Fatalf("sources=%+v", got.Sources)
	}
}

func TestGetDocumentsPartialFailure(t *testing.T) {
	t.Parallel()

	repo := &memoryRepo{}
	svc := &service.Service{
		Sales:   &fakeClient{docs: []domain.Document{{ID: "s1", Source: "sales-system"}}},
		Service: &fakeClient{err: errors.New("timeout")},
		Repo:    repo,
	}

	got := svc.GetDocuments(context.Background(), "WVWZZZ1JZXW000001")
	if len(got.Documents) != 1 {
		t.Fatalf("documents=%d", len(got.Documents))
	}
	if got.Sources["service"].Status != "error" {
		t.Fatalf("service status=%+v", got.Sources["service"])
	}
	if len(repo.records) != 1 || repo.records[0].ServiceStatus != "error" {
		t.Fatalf("repo=%+v", repo.records)
	}
}

func TestGetDocumentsBothFailure(t *testing.T) {
	t.Parallel()

	svc := &service.Service{
		Sales:   &fakeClient{err: errors.New("sales down")},
		Service: &fakeClient{err: errors.New("service down")},
	}

	got := svc.GetDocuments(context.Background(), "WVWZZZ1JZXW000001")
	if len(got.Documents) != 0 {
		t.Fatalf("documents=%d", len(got.Documents))
	}
	if got.Sources["sales"].Status != "error" || got.Sources["service"].Status != "error" {
		t.Fatalf("sources=%+v", got.Sources)
	}
}
