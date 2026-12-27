//go:build cgo

package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/config"
	"net/http"
	"testing"
	"time"
)

func TestTransactionCreateAndList(t *testing.T) {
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
	cashID := objectField(t, payload, "wallets")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/wallets", map[string]any{
		"name": "Bank", "balance": 0,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create destination wallet: got %d %#v", code, payload)
	}
	bankID := objectField(t, payload, "wallets")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/categories", map[string]any{
		"name": "Food", "type": "expense",
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create category: got %d %#v", code, payload)
	}
	categoryID := objectField(t, payload, "categories")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/tr/create", map[string]any{
		"amount": 25000, "type": "expense", "description": "Lunch",
		"currency": "IDR", "date": time.Now().Format(time.RFC3339),
		"wallet_id": cashID, "category_id": categoryID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create expense: got %d %#v", code, payload)
	}
	tx := objectField(t, payload, "transactions")
	if tx["WalletID"] != cashID || tx["Amount"].(float64) != 25000 {
		t.Fatalf("unexpected created transaction: %#v", tx)
	}
	if tx["AfterTransaction"] != "75000" {
		t.Fatalf("unexpected after transaction balance: %#v", tx["AfterTransaction"])
	}

	var wallet database.Wallet
	if err := db.First(&wallet, "id = ?", cashID).Error; err != nil {
		t.Fatalf("load wallet: %v", err)
	}
	if wallet.Balance != 75000 {
		t.Fatalf("expense should deduct balance, got %d", wallet.Balance)
	}

	code, payload = doJSON(t, router, http.MethodPost, "/api/tr/create", map[string]any{
		"amount": 100000, "type": "income", "wallet_id": cashID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create income: got %d %#v", code, payload)
	}
	if err := db.First(&wallet, "id = ?", cashID).Error; err != nil {
		t.Fatalf("load wallet: %v", err)
	}
	if wallet.Balance != 175000 {
		t.Fatalf("income should add balance, got %d", wallet.Balance)
	}

	code, payload = doJSON(t, router, http.MethodPost, "/api/tr/create", map[string]any{
		"amount": 50000, "type": "transfer", "wallet_id": cashID, "to_wallet_id": bankID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create transfer: got %d %#v", code, payload)
	}
	var bank database.Wallet
	if err := db.First(&wallet, "id = ?", cashID).Error; err != nil {
		t.Fatalf("load source wallet: %v", err)
	}
	if err := db.First(&bank, "id = ?", bankID).Error; err != nil {
		t.Fatalf("load destination wallet: %v", err)
	}
	if wallet.Balance != 125000 || bank.Balance != 50000 {
		t.Fatalf("unexpected transfer balances: cash=%d bank=%d", wallet.Balance, bank.Balance)
	}

	code, payload = doJSON(t, router, http.MethodPost, "/api/tr/create", map[string]any{
		"amount": 500000, "type": "expense", "wallet_id": cashID,
	}, cookieA)
	if code != http.StatusBadRequest {
		t.Fatalf("insufficient balance should fail: got %d %#v", code, payload)
	}
	code, payload = doJSON(t, router, http.MethodPost, "/api/tr/create", map[string]any{
		"amount": 1000, "type": "expense", "wallet_id": cashID, "to_wallet_id": bankID,
	}, cookieA)
	if code != http.StatusBadRequest {
		t.Fatalf("expense with to_wallet_id should fail: got %d %#v", code, payload)
	}

	code, payload = doJSON(t, router, http.MethodPost, "/api/wallets", map[string]any{
		"name": "Bob Cash", "balance": 100000,
	}, cookieB)
	if code != http.StatusCreated {
		t.Fatalf("create bob wallet: got %d %#v", code, payload)
	}
	bobWalletID := objectField(t, payload, "wallets")["ID"].(string)

	code, payload = doJSON(t, router, http.MethodPost, "/api/tr/create", map[string]any{
		"amount": 1000, "type": "expense", "wallet_id": bobWalletID,
	}, cookieA)
	if code != http.StatusBadRequest {
		t.Fatalf("using another user's wallet should fail: got %d %#v", code, payload)
	}

	code, payload = doJSON(t, router, http.MethodGet, "/api/tr/list", nil, cookieB)
	if code != http.StatusOK || listLen(t, payload, "transactions") != 0 {
		t.Fatalf("other user should not list transactions: got %d %#v", code, payload)
	}
	code, payload = doJSON(t, router, http.MethodGet, "/api/tr/list", nil, cookieA)
	if code != http.StatusOK || listLen(t, payload, "transactions") != 3 {
		t.Fatalf("owner should list 3 transactions: got %d %#v", code, payload)
	}

	var count int64
	if err := db.Model(&database.Transaction{}).Count(&count).Error; err != nil {
		t.Fatalf("count transactions: %v", err)
	}
	if count != 3 {
		t.Fatalf("failed requests must not create transactions, got %d", count)
	}
}
