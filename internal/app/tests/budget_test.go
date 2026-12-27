//go:build cgo

package tests

import (
	"backend-go/internal/config"
	"net/http"
	"testing"
)

func TestBudgetOwnership(t *testing.T) {
	db := newTestDB(t)
	cfg := config.AppConfig{SessionCookieName: "session_id"}
	_, cookieA := createTestUser(t, db, "Alice", "alice@example.com", cfg.SessionCookieName)
	_, cookieB := createTestUser(t, db, "Bob", "bob@example.com", cfg.SessionCookieName)
	router := newTestRouter(db, cfg)

	code, payload := doJSON(t, router, http.MethodPost, "/api/wallets", map[string]any{
		"name": "Cash", "balance": 100000,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create wallet: got %d %#v", code, payload)
	}
	walletID := objectField(t, payload, "wallets")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/categories", map[string]any{
		"name": "Food", "type": "expense",
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create category: got %d %#v", code, payload)
	}
	categoryID := objectField(t, payload, "categories")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/budgets", map[string]any{
		"amount": 500000, "wallet_id": walletID, "category_id": categoryID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create budget: got %d %#v", code, payload)
	}
	code, payload = doJSON(t, router, http.MethodPost, "/api/budgets", map[string]any{
		"amount": 500000, "wallet_id": walletID, "category_id": categoryID,
	}, cookieB)
	if code != http.StatusBadRequest {
		t.Fatalf("budget with another user's wallet should fail: got %d %#v", code, payload)
	}
}
