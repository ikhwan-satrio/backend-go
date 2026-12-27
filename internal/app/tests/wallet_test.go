//go:build cgo

package tests

import (
	"backend-go/internal/config"
	"net/http"
	"testing"
)

func TestWalletCreateUpdateAndOwnership(t *testing.T) {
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

	code, payload = doJSON(t, router, http.MethodGet, "/api/wallets", nil, cookieB)
	if code != http.StatusOK || listLen(t, payload, "wallets") != 0 {
		t.Fatalf("other user should not list wallet: got %d %#v", code, payload)
	}
	code, _ = doJSON(t, router, http.MethodGet, "/api/wallets/"+walletID, nil, cookieB)
	if code != http.StatusNotFound {
		t.Fatalf("other user get wallet: got %d", code)
	}

	code, payload = doJSON(t, router, http.MethodPut, "/api/wallets/"+walletID, map[string]any{
		"name": "Cash Updated", "type": "bank", "balance": 250000, "currency": "IDR",
	}, cookieA)
	if code != http.StatusOK || objectField(t, payload, "wallets")["Name"] != "Cash Updated" {
		t.Fatalf("update wallet: got %d %#v", code, payload)
	}
}
