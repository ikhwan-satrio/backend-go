package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/budget"
	"net/http"
	"strings"

	"gorm.io/gorm"
)

type BudgetController struct {
	DB *gorm.DB
}

func (c *BudgetController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req budget.BudgetReq
	if !decodeJSON(w, r, &req) {
		return
	}

	amount, walletID, period, categoryID, organizationID, err := c.validate(r, userID, &req)
	if err != nil {
		writeError(w, err, "create budget")
		return
	}

	item := &database.Budget{
		Amount:         amount,
		WalletID:       walletID,
		Period:         period,
		CategoryID:     categoryID,
		OrganizationID: organizationID,
		UserID:         userID,
	}
	createRecord(w, r, c.DB, item, "budgets", "budget")
}

func (c *BudgetController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := loadOwned[database.Budget](r, c.DB, userID)
	if err != nil {
		writeError(w, err, "load budget")
		return
	}

	var req budget.BudgetReq
	if !decodeJSON(w, r, &req) {
		return
	}

	amount, walletID, period, categoryID, organizationID, err := c.validate(r, userID, &req)
	if err != nil {
		writeError(w, err, "update budget")
		return
	}

	item.Amount = amount
	item.WalletID = walletID
	item.Period = period
	item.CategoryID = categoryID
	item.OrganizationID = organizationID
	updateRecord(w, r, c.DB, item, "budgets", "budget")
}

func (c *BudgetController) validate(r *http.Request, userID string, req *budget.BudgetReq) (int64, string, database.BudgetPeriod, string, *string, error) {
	if req.Amount <= 0 {
		return 0, "", "", "", nil, invalid("amount must be greater than 0")
	}

	walletID, err := ownedRequiredID(r.Context(), c.DB, &database.Wallet{}, userID, req.WalletID, "wallet_id")
	if err != nil {
		return 0, "", "", "", nil, err
	}
	categoryID, err := ownedRequiredID(r.Context(), c.DB, &database.Category{}, userID, req.CategoryID, "category_id")
	if err != nil {
		return 0, "", "", "", nil, err
	}

	period := database.BudgetPeriod(strings.ToLower(strings.TrimSpace(req.Period)))
	if period == "" {
		period = database.BudgetMonthly
	}
	switch period {
	case database.BudgetMonthly, database.BudgetYearly:
	default:
		return 0, "", "", "", nil, invalid("period must be monthly or yearly")
	}

	organizationID, err := validateOrganizationAccess(r.Context(), c.DB, userID, req.OrganizationID)
	if err != nil {
		return 0, "", "", "", nil, err
	}

	return req.Amount, walletID, period, categoryID, organizationID, nil
}
