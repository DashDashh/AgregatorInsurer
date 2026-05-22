package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kirilltahmazidi/aggregator/src/registry_component/auth"
	"github.com/kirilltahmazidi/aggregator/src/shared/domain"
)

type fakeStore struct {
	alerts     []*domain.SecurityAlert
	resolvedID string
	status     string
	limit      int
}

func (f *fakeStore) ListSecurityAlerts(status string, limit int) []*domain.SecurityAlert {
	f.status = status
	f.limit = limit
	return f.alerts
}

func (f *fakeStore) ResolveSecurityAlert(id string) bool {
	f.resolvedID = id
	return id == "alert-1"
}

func TestListAlertsRequiresOperator(t *testing.T) {
	token, err := auth.NewToken("customer-1", "customer", "test-secret")
	if err != nil {
		t.Fatalf("NewToken returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/security/alerts", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	NewHandler(&fakeStore{}, "test-secret").ListAlerts(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestListAlertsRequiresAuth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/security/alerts", nil)
	rec := httptest.NewRecorder()

	NewHandler(&fakeStore{}, "test-secret").ListAlerts(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestListAlertsReturnsStoredAlerts(t *testing.T) {
	token, err := auth.NewToken("operator-1", "operator", "test-secret")
	if err != nil {
		t.Fatalf("NewToken returned error: %v", err)
	}
	repo := &fakeStore{alerts: []*domain.SecurityAlert{{
		ID:        "alert-1",
		Code:      "incident_reported",
		Severity:  "high",
		Source:    "incident",
		Message:   "negative order scenario registered",
		Status:    "open",
		CreatedAt: time.Now().UTC(),
	}}}

	req := httptest.NewRequest(http.MethodGet, "/security/alerts?status=open&limit=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	NewHandler(repo, "test-secret").ListAlerts(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if repo.status != "open" || repo.limit != 5 {
		t.Fatalf("query passed to store = status %q limit %d, want open/5", repo.status, repo.limit)
	}
}

func TestListAlertsUsesDefaultLimitForInvalidLimit(t *testing.T) {
	token, err := auth.NewToken("operator-1", "operator", "test-secret")
	if err != nil {
		t.Fatalf("NewToken returned error: %v", err)
	}
	repo := &fakeStore{}

	req := httptest.NewRequest(http.MethodGet, "/security/alerts?limit=bad", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	NewHandler(repo, "test-secret").ListAlerts(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if repo.limit != 100 {
		t.Fatalf("limit = %d, want 100", repo.limit)
	}
}

func TestResolveAlert(t *testing.T) {
	token, err := auth.NewToken("operator-1", "operator", "test-secret")
	if err != nil {
		t.Fatalf("NewToken returned error: %v", err)
	}
	repo := &fakeStore{}

	req := httptest.NewRequest(http.MethodPost, "/security/alerts/alert-1/resolve", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	NewHandler(repo, "test-secret").ResolveAlert(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if repo.resolvedID != "alert-1" {
		t.Fatalf("resolvedID = %q, want alert-1", repo.resolvedID)
	}
}

func TestResolveAlertRejectsEmptyID(t *testing.T) {
	token, err := auth.NewToken("operator-1", "operator", "test-secret")
	if err != nil {
		t.Fatalf("NewToken returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/security/alerts//resolve", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	NewHandler(&fakeStore{}, "test-secret").ResolveAlert(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestResolveAlertReturnsNotFound(t *testing.T) {
	token, err := auth.NewToken("operator-1", "operator", "test-secret")
	if err != nil {
		t.Fatalf("NewToken returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/security/alerts/missing/resolve", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	NewHandler(&fakeStore{}, "test-secret").ResolveAlert(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
