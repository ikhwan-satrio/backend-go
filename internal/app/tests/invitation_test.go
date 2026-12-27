//go:build cgo

package tests

import (
	"backend-go/internal/config"
	"net/http"
	"testing"
	"time"
)

func TestInvitationOwnership(t *testing.T) {
	db := newTestDB(t)
	cfg := config.AppConfig{SessionCookieName: "session_id"}
	_, cookieA := createTestUser(t, db, "Alice", "alice@example.com", cfg.SessionCookieName)
	_, cookieB := createTestUser(t, db, "Bob", "bob@example.com", cfg.SessionCookieName)
	router := newTestRouter(db, cfg)

	code, payload := doJSON(t, router, http.MethodPost, "/api/organizations", map[string]any{
		"name": "Acme", "slug": "acme",
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create organization: got %d %#v", code, payload)
	}
	orgID := objectField(t, payload, "organizations")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/invitations", map[string]any{
		"organization_id": orgID, "email": "carol@example.com",
		"expires_at": time.Now().Add(24 * time.Hour).Format(time.RFC3339),
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("owner create invitation: got %d %#v", code, payload)
	}
	invitationID := objectField(t, payload, "invitations")["ID"].(string)
	code, payload = doJSON(t, router, http.MethodGet, "/api/invitations", nil, cookieB)
	if code != http.StatusOK || listLen(t, payload, "invitations") != 0 {
		t.Fatalf("non-owner should not list invitations: got %d %#v", code, payload)
	}
	code, _ = doJSON(t, router, http.MethodPut, "/api/invitations/"+invitationID, map[string]any{
		"email": "carol@example.com", "status": "accepted",
		"expires_at": time.Now().Add(48 * time.Hour).Format(time.RFC3339),
	}, cookieB)
	if code != http.StatusNotFound {
		t.Fatalf("non-owner update invitation should be hidden: got %d", code)
	}
}
