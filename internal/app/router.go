package app

import (
	"backend-go/internal/app/controller"
	"backend-go/internal/app/database"
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/auth"
	"backend-go/internal/auth/providers"
	"backend-go/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func (a *AppBootstrap) CreateRouter() chi.Router {
	r := chi.NewRouter()
	cfg := a.cfg

	sessions := &auth.SessionService{
		DB:         a.db,
		CookieName: cfg.SessionCookieName,
		SessionTTL: cfg.SessionDuration,
		IsHTTPS:    cfg.IsHTTPS,
	}

	githubProvider := providers.NewGitHubProvider(providers.GitHubConfig{
		ClientID:     cfg.GitHubClientID,
		ClientSecret: cfg.GitHubClientSecret,
		RedirectURL:  cfg.GitHubRedirectURL,
	})

	authController := &controller.AuthController{
		AppConfig: cfg,
		Service: &service.AuthService{
			AppConfig: cfg,
			DB:        a.db,
			Sessions:  sessions,
		},
	}
	oauthController := &controller.OAuthController{
		AppConfig: cfg,
		Sessions:  sessions,
		Providers: map[string]providers.OAuthProvider{
			githubProvider.ProviderName(): githubProvider,
		},
		Service: &service.OAuthService{DB: a.db},
	}
	walletController := &controller.WalletController{Service: &service.WalletService{DB: a.db}}
	categoryController := &controller.CategoryController{Service: &service.CategoryService{DB: a.db}}
	budgetController := &controller.BudgetController{Service: &service.BudgetService{DB: a.db}}
	recurringController := &controller.RecurringTransactionController{Service: &service.RecurringTransactionService{DB: a.db}}
	goalController := &controller.FinancialGoalController{Service: &service.FinancialGoalService{DB: a.db}}
	organizationController := &controller.OrganizationController{Service: &service.OrganizationService{DB: a.db}}
	memberController := &controller.MemberController{Service: &service.MemberService{DB: a.db}}
	invitationController := &controller.InvitationController{Service: &service.InvitationService{DB: a.db}}
	transactionController := &controller.TransactionController{Service: &service.TransactionService{DB: a.db}}

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authController.RegisterPost)
		r.Post("/login", authController.LoginPost)
		r.Post("/logout", authController.LogoutPost)
		r.Get("/logout", authController.LogoutGet)

		r.Get("/oauth/github", oauthController.Login("github"))
		r.Get("/oauth/github/callback", oauthController.Callback("github"))

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireSession(a.db, cfg))
			r.Get("/me", authController.MeGet)
			r.Get("/callback", authController.MeGet)
		})
	})

	r.Route("/tr", func(r chi.Router) {
		r.Use(middleware.RequireSession(a.db, cfg))
		r.Get("/list", transactionController.Get)
		r.Post("/create", transactionController.Create)
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireSession(a.db, cfg))

		httpapi.RegisterUserCRUD[database.Wallet](
			r, a.db, "wallets", "wallets", "wallet",
			walletController.Create, walletController.Update,
		)
		httpapi.RegisterUserCRUD[database.Category](
			r, a.db, "categories", "categories", "category",
			categoryController.Create, categoryController.Update,
		)
		httpapi.RegisterUserCRUD[database.Budget](
			r, a.db, "budgets", "budgets", "budget",
			budgetController.Create, budgetController.Update,
		)
		httpapi.RegisterUserCRUD[database.RecurringTransaction](
			r, a.db, "recurring-transactions", "recurring_transactions", "recurring transaction",
			recurringController.Create, recurringController.Update,
		)
		httpapi.RegisterUserCRUD[database.FinancialGoal](
			r, a.db, "financial-goals", "financial_goals", "financial goal",
			goalController.Create, goalController.Update,
		)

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
