package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/recurringtransaction"
	"net/http"
	"strings"

	"gorm.io/gorm"
)

type RecurringTransactionController struct {
	DB *gorm.DB
}

func (c *RecurringTransactionController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req recurringtransaction.RecurringTransactionReq
	if !decodeJSON(w, r, &req) {
		return
	}

	values, err := c.validate(r, userID, &req)
	if err != nil {
		writeError(w, err, "create recurring transaction")
		return
	}
	values.UserID = userID
	values.IsActive = true
	if req.IsActive != nil {
		values.IsActive = *req.IsActive
	}

	createRecord(w, r, c.DB, values, "recurring_transactions", "recurring transaction")
}

func (c *RecurringTransactionController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := loadOwned[database.RecurringTransaction](r, c.DB, userID)
	if err != nil {
		writeError(w, err, "load recurring transaction")
		return
	}

	var req recurringtransaction.RecurringTransactionReq
	if !decodeJSON(w, r, &req) {
		return
	}

	values, err := c.validate(r, userID, &req)
	if err != nil {
		writeError(w, err, "update recurring transaction")
		return
	}

	item.Amount = values.Amount
	item.Type = values.Type
	item.Description = values.Description
	item.Frequency = values.Frequency
	item.StartDate = values.StartDate
	item.NextRunDate = values.NextRunDate
	item.LastRunDate = values.LastRunDate
	item.WalletID = values.WalletID
	item.ToWalletID = values.ToWalletID
	item.CategoryID = values.CategoryID
	item.OrganizationID = values.OrganizationID
	if req.IsActive != nil {
		item.IsActive = *req.IsActive
	}
	updateRecord(w, r, c.DB, item, "recurring_transactions", "recurring transaction")
}

func (c *RecurringTransactionController) validate(r *http.Request, userID string, req *recurringtransaction.RecurringTransactionReq) (*database.RecurringTransaction, error) {
	if req.Amount <= 0 {
		return nil, invalid("amount must be greater than 0")
	}

	txType := database.TransactionType(strings.TrimSpace(req.Type))
	switch txType {
	case database.TransactionIncome, database.TransactionExpense, database.TransactionTransfer:
	default:
		return nil, invalid("type must be income, expense, or transfer")
	}

	frequency := database.RecurringFrequency(strings.ToLower(strings.TrimSpace(req.Frequency)))
	switch frequency {
	case database.FrequencyDaily, database.FrequencyWeekly, database.FrequencyMonthly, database.FrequencyYearly:
	default:
		return nil, invalid("frequency must be daily, weekly, monthly, or yearly")
	}

	if req.StartDate.IsZero() {
		return nil, invalid("start_date is required")
	}
	if req.NextRunDate.IsZero() {
		return nil, invalid("next_run_date is required")
	}

	walletID, err := ownedRequiredID(r.Context(), c.DB, &database.Wallet{}, userID, req.WalletID, "wallet_id")
	if err != nil {
		return nil, err
	}
	toWalletID, err := ownedOptionalID(r.Context(), c.DB, &database.Wallet{}, userID, req.ToWalletID, "to_wallet_id")
	if err != nil {
		return nil, err
	}
	if txType == database.TransactionTransfer && (toWalletID == nil || *toWalletID == walletID) {
		return nil, invalid("transfer requires a different to_wallet_id")
	}
	categoryID, err := ownedOptionalID(r.Context(), c.DB, &database.Category{}, userID, req.CategoryID, "category_id")
	if err != nil {
		return nil, err
	}
	organizationID, err := validateOrganizationAccess(r.Context(), c.DB, userID, req.OrganizationID)
	if err != nil {
		return nil, err
	}

	return &database.RecurringTransaction{
		Amount:         req.Amount,
		Type:           txType,
		Description:    optionalString(req.Description),
		Frequency:      frequency,
		StartDate:      req.StartDate,
		NextRunDate:    req.NextRunDate,
		LastRunDate:    req.LastRunDate,
		WalletID:       walletID,
		ToWalletID:     toWalletID,
		CategoryID:     categoryID,
		OrganizationID: organizationID,
	}, nil
}
