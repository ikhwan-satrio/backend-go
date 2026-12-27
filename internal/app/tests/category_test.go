//go:build cgo

package tests

import (
	"backend-go/internal/config"
	"net/http"
	"testing"
)

func TestCategoryCreateAndDelete(t *testing.T) {
	db := newTestDB(t)
	cfg := config.AppConfig{SessionCookieName: "session_id"}
	_, cookieA := createTestUser(t, db, "Alice", "alice@example.com", cfg.SessionCookieName)
	router := newTestRouter(db, cfg)

	code, payload := doJSON(t, router, http.MethodPost, "/api/categories", map[string]any{
		"name": "Food", "type": "expense",
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create category: got %d %#v", code, payload)
	}
	categoryID := objectField(t, payload, "categories")["ID"].(string)

	code, _ = doJSON(t, router, http.MethodDelete, "/api/categories/"+categoryID, nil, cookieA)
	if code != http.StatusOK {
		t.Fatalf("delete category: got %d", code)
	}
	code, _ = doJSON(t, router, http.MethodGet, "/api/categories/"+categoryID, nil, cookieA)
	if code != http.StatusNotFound {
		t.Fatalf("deleted category should be 404: got %d", code)
	}
}
