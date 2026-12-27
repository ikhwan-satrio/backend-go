//go:build cgo

package tests

import (
	"backend-go/internal/app/database"
	"backend-go/internal/app/service"
	"backend-go/internal/config"
	"net/http"
	"testing"
)

func TestMemberManagement(t *testing.T) {
	db := newTestDB(t)
	cfg := config.AppConfig{SessionCookieName: "session_id"}
	_, cookieA := createTestUser(t, db, "Alice", "alice@example.com", cfg.SessionCookieName)
	userB, cookieB := createTestUser(t, db, "Bob", "bob@example.com", cfg.SessionCookieName)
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

	code, payload = doJSON(t, router, http.MethodPost, "/api/members", map[string]any{
		"organization_id": orgID, "user_id": userB.ID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("owner add member: got %d %#v", code, payload)
	}
	memberID := objectField(t, payload, "members")["ID"].(string)
	code, _ = doJSON(t, router, http.MethodPut, "/api/members/"+ownerMember.ID, map[string]any{
		"role": "member",
	}, cookieA)
	if code != http.StatusBadRequest {
		t.Fatalf("demoting last owner should fail: got %d", code)
	}
	code, payload = doJSON(t, router, http.MethodPost, "/api/members", map[string]any{
		"organization_id": orgID, "user_id": userB.ID,
	}, cookieB)
	if code != http.StatusForbidden {
		t.Fatalf("non-owner add member should be forbidden: got %d %#v", code, payload)
	}
	code, _ = doJSON(t, router, http.MethodDelete, "/api/members/"+memberID, nil, cookieB)
	if code != http.StatusNotFound {
		t.Fatalf("non-owner delete member should be hidden: got %d", code)
	}
}
