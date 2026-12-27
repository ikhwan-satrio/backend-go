//go:build cgo

package tests

import (
	"backend-go/internal/config"
	"net/http"
	"testing"
)

func TestFinancialGoalCreate(t *testing.T) {
	db := newTestDB(t)
	cfg := config.AppConfig{SessionCookieName: "session_id"}
	_, cookieA := createTestUser(t, db, "Alice", "alice@example.com", cfg.SessionCookieName)
	router := newTestRouter(db, cfg)

	code, payload := doJSON(t, router, http.MethodPost, "/api/wallets", map[string]any{
		"name": "Cash", "balance": 100000,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create wallet: got %d %#v", code, payload)
	}
	walletID := objectField(t, payload, "wallets")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/financial-goals", map[string]any{
		"name": "Emergency", "target_amount": 1000000, "wallet_id": walletID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create goal: got %d %#v", code, payload)
	}
}
