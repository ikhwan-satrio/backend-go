//go:build cgo

package tests

import (
	"backend-go/internal/app/database"
	"backend-go/internal/app/service"
	"backend-go/internal/config"
	"net/http"
	"testing"
)

func TestOrganizationOwnership(t *testing.T) {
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

	var ownerMember database.Member
	if err := db.Where("organization_id = ? AND role = ?", orgID, service.RoleOwner).First(&ownerMember).Error; err != nil {
		t.Fatalf("owner member should be created: %v", err)
	}
	code, payload = doJSON(t, router, http.MethodPost, "/api/organizations", map[string]any{
		"name": "Acme 2", "slug": "acme",
	}, cookieB)
	if code != http.StatusConflict {
		t.Fatalf("duplicate slug should conflict: got %d %#v", code, payload)
	}
	code, _ = doJSON(t, router, http.MethodGet, "/api/organizations/"+orgID, nil, cookieB)
	if code != http.StatusNotFound {
		t.Fatalf("non-member get organization: got %d", code)
	}
	code, payload = doJSON(t, router, http.MethodPost, "/api/wallets", map[string]any{
		"name": "Org Wallet", "organization_id": orgID,
	}, cookieB)
	if code != http.StatusBadRequest {
		t.Fatalf("non-member organization wallet should fail: got %d %#v", code, payload)
	}
	code, payload = doJSON(t, router, http.MethodPost, "/api/wallets", map[string]any{
		"name": "Org Wallet", "organization_id": orgID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("member organization wallet should succeed: got %d %#v", code, payload)
	}
}
