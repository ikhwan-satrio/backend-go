//go:build cgo

package tests

import (
	"backend-go/internal/config"
	"net/http"
	"testing"
	"time"
)

func TestRecurringTransactionCreate(t *testing.T) {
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

	code, payload = doJSON(t, router, http.MethodPost, "/api/categories", map[string]any{
		"name": "Food", "type": "expense",
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create category: got %d %#v", code, payload)
	}
	categoryID := objectField(t, payload, "categories")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/recurring-transactions", map[string]any{
		"amount": 10000, "type": "transfer", "frequency": "monthly",
		"start_date": time.Now().Format(time.RFC3339), "next_run_date": time.Now().AddDate(0, 1, 0).Format(time.RFC3339),
		"wallet_id": walletID,
	}, cookieA)
	if code != http.StatusBadRequest {
		t.Fatalf("transfer without target wallet should fail: got %d %#v", code, payload)
	}
	code, payload = doJSON(t, router, http.MethodPost, "/api/recurring-transactions", map[string]any{
		"amount": 10000, "type": "expense", "frequency": "monthly",
		"start_date": time.Now().Format(time.RFC3339), "next_run_date": time.Now().AddDate(0, 1, 0).Format(time.RFC3339),
		"wallet_id": walletID, "category_id": categoryID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create recurring transaction: got %d %#v", code, payload)
	}
}
