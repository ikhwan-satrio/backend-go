package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/financialgoal"
	"net/http"

	"gorm.io/gorm"
)

type FinancialGoalController struct {
	DB *gorm.DB
}

func (c *FinancialGoalController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req financialgoal.FinancialGoalReq
	if !decodeJSON(w, r, &req) {
		return
	}

	values, err := c.validate(r, userID, &req)
	if err != nil {
		writeError(w, err, "create financial goal")
		return
	}
	values.UserID = userID

	createRecord(w, r, c.DB, values, "financial_goals", "financial goal")
}

func (c *FinancialGoalController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := loadOwned[database.FinancialGoal](r, c.DB, userID)
	if err != nil {
		writeError(w, err, "load financial goal")
		return
	}

	var req financialgoal.FinancialGoalReq
	if !decodeJSON(w, r, &req) {
		return
	}

	values, err := c.validate(r, userID, &req)
	if err != nil {
		writeError(w, err, "update financial goal")
		return
	}

	item.Name = values.Name
	item.TargetAmount = values.TargetAmount
	item.CurrentAmount = values.CurrentAmount
	item.Deadline = values.Deadline
	item.WalletID = values.WalletID
	item.OrganizationID = values.OrganizationID
	updateRecord(w, r, c.DB, item, "financial_goals", "financial goal")
}

func (c *FinancialGoalController) validate(r *http.Request, userID string, req *financialgoal.FinancialGoalReq) (*database.FinancialGoal, error) {
	name, err := requiredString(req.Name, "name")
	if err != nil {
		return nil, err
	}
	if req.TargetAmount <= 0 {
		return nil, invalid("target_amount must be greater than 0")
	}
	if req.CurrentAmount < 0 {
		return nil, invalid("current_amount must not be negative")
	}

	walletID, err := ownedRequiredID(r.Context(), c.DB, &database.Wallet{}, userID, req.WalletID, "wallet_id")
	if err != nil {
		return nil, err
	}
	organizationID, err := validateOrganizationAccess(r.Context(), c.DB, userID, req.OrganizationID)
	if err != nil {
		return nil, err
	}

	return &database.FinancialGoal{
		Name:           name,
		TargetAmount:   req.TargetAmount,
		CurrentAmount:  req.CurrentAmount,
		Deadline:       req.Deadline,
		WalletID:       walletID,
		OrganizationID: organizationID,
	}, nil
}
