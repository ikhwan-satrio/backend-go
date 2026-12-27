//go:build cgo

package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/auth"
	"backend-go/internal/config"
	"backend-go/internal/middleware"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := "file:" + t.Name() + "?mode=memory&cache=shared&_foreign_keys=on"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	return db
}

func newTestRouter(db *gorm.DB, cfg config.AppConfig) chi.Router {
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.RequireSession(db, cfg))

		walletController := &WalletController{DB: db}
		categoryController := &CategoryController{DB: db}
		budgetController := &BudgetController{DB: db}
		recurringController := &RecurringTransactionController{DB: db}
		goalController := &FinancialGoalController{DB: db}
		organizationController := &OrganizationController{DB: db}
		memberController := &MemberController{DB: db}
		invitationController := &InvitationController{DB: db}
		transactionController := &TransactionController{DB: db}

		r.Route("/tr", func(r chi.Router) {
			r.Get("/list", transactionController.Get)
			r.Post("/create", transactionController.Create)
		})

		RegisterUserCRUD[database.Wallet](r, db, "wallets", "wallets", "wallet", walletController.Create, walletController.Update)
		RegisterUserCRUD[database.Category](r, db, "categories", "categories", "category", categoryController.Create, categoryController.Update)
		RegisterUserCRUD[database.Budget](r, db, "budgets", "budgets", "budget", budgetController.Create, budgetController.Update)
		RegisterUserCRUD[database.RecurringTransaction](r, db, "recurring-transactions", "recurring_transactions", "recurring transaction", recurringController.Create, recurringController.Update)
		RegisterUserCRUD[database.FinancialGoal](r, db, "financial-goals", "financial_goals", "financial goal", goalController.Create, goalController.Update)

		r.Route("/organizations", func(r chi.Router) {
			r.Get("/", organizationController.List)
			r.Post("/", organizationController.Create)
			r.Get("/{id}", organizationController.Get)
			r.Put("/{id}", organizationController.Update)
			r.Delete("/{id}", organizationController.Delete)
		})
		r.Route("/members", func(r chi.Router) {
			r.Get("/", memberController.List)
			r.Post("/", memberController.Create)
			r.Get("/{id}", memberController.Get)
			r.Put("/{id}", memberController.Update)
			r.Delete("/{id}", memberController.Delete)
		})
		r.Route("/invitations", func(r chi.Router) {
			r.Get("/", invitationController.List)
			r.Post("/", invitationController.Create)
			r.Get("/{id}", invitationController.Get)
			r.Put("/{id}", invitationController.Update)
			r.Delete("/{id}", invitationController.Delete)
		})
	})
	return r
}

func createTestUser(t *testing.T, db *gorm.DB, name, email, sessionName string) (database.User, *http.Cookie) {
	t.Helper()
	user := database.User{ID: uuid.NewString(), Name: name, Email: email}
	if err := db.Omit(clause.Associations).Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	rawToken := uuid.NewString()
	session := database.Session{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		Token:     auth.HashSessionToken(rawToken),
		ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := db.Omit(clause.Associations).Create(&session).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	return user, &http.Cookie{Name: sessionName, Value: rawToken}
}

func doJSON(t *testing.T, router http.Handler, method, path string, body any, cookie *http.Cookie) (int, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var payload map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decode response %s %s (%d): %v body=%s", method, path, rec.Code, err, rec.Body.String())
		}
	}
	return rec.Code, payload
}

func objectField(t *testing.T, payload map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := payload[key].(map[string]any)
	if !ok {
		t.Fatalf("expected object field %q, got %#v", key, payload)
	}
	return value
}

func listLen(t *testing.T, payload map[string]any, key string) int {
	t.Helper()
	value, ok := payload[key].([]any)
	if !ok {
		t.Fatalf("expected list field %q, got %#v", key, payload)
	}
	return len(value)
}

func TestCRUDRoutesAndOwnership(t *testing.T) {
	db := newTestDB(t)
	cfg := config.AppConfig{SessionCookieName: "session_id"}
	_, cookieA := createTestUser(t, db, "Alice", "alice@example.com", cfg.SessionCookieName)
	userB, cookieB := createTestUser(t, db, "Bob", "bob@example.com", cfg.SessionCookieName)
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

	code, payload = doJSON(t, router, http.MethodPost, "/api/financial-goals", map[string]any{
		"name": "Emergency", "target_amount": 1000000, "wallet_id": walletID,
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create goal: got %d %#v", code, payload)
	}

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

	code, payload = doJSON(t, router, http.MethodPost, "/api/organizations", map[string]any{
		"name": "Acme", "slug": "acme",
	}, cookieA)
	if code != http.StatusCreated {
		t.Fatalf("create organization: got %d %#v", code, payload)
	}
	orgID := objectField(t, payload, "organizations")["ID"].(string)

	var ownerMember database.Member
	if err := db.Where("organization_id = ? AND role = ?", orgID, roleOwner).First(&ownerMember).Error; err != nil {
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

	code, _ = doJSON(t, router, http.MethodDelete, "/api/categories/"+categoryID, nil, cookieA)
	if code != http.StatusOK {
		t.Fatalf("delete category: got %d", code)
	}
	code, _ = doJSON(t, router, http.MethodGet, "/api/categories/"+categoryID, nil, cookieA)
	if code != http.StatusNotFound {
		t.Fatalf("deleted category should be 404: got %d", code)
	}
}
