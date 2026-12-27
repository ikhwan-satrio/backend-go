//go:build cgo

package tests

import (
	"backend-go/internal/app/controller"
	"backend-go/internal/app/database"
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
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

		walletController := &controller.WalletController{Service: &service.WalletService{DB: db}}
		categoryController := &controller.CategoryController{Service: &service.CategoryService{DB: db}}
		budgetController := &controller.BudgetController{Service: &service.BudgetService{DB: db}}
		recurringController := &controller.RecurringTransactionController{Service: &service.RecurringTransactionService{DB: db}}
		goalController := &controller.FinancialGoalController{Service: &service.FinancialGoalService{DB: db}}
		organizationController := &controller.OrganizationController{Service: &service.OrganizationService{DB: db}}
		memberController := &controller.MemberController{Service: &service.MemberService{DB: db}}
		invitationController := &controller.InvitationController{Service: &service.InvitationService{DB: db}}
		transactionController := &controller.TransactionController{Service: &service.TransactionService{DB: db}}

		r.Route("/tr", func(r chi.Router) {
			r.Get("/list", transactionController.Get)
			r.Post("/create", transactionController.Create)
		})

		httpapi.RegisterUserCRUD[database.Wallet](r, db, "wallets", "wallets", "wallet", walletController.Create, walletController.Update)
		httpapi.RegisterUserCRUD[database.Category](r, db, "categories", "categories", "category", categoryController.Create, categoryController.Update)
		httpapi.RegisterUserCRUD[database.Budget](r, db, "budgets", "budgets", "budget", budgetController.Create, budgetController.Update)
		httpapi.RegisterUserCRUD[database.RecurringTransaction](r, db, "recurring-transactions", "recurring_transactions", "recurring transaction", recurringController.Create, recurringController.Update)
		httpapi.RegisterUserCRUD[database.FinancialGoal](r, db, "financial-goals", "financial_goals", "financial goal", goalController.Create, goalController.Update)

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
