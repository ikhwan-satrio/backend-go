package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/budget"
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BudgetService struct {
	DB *gorm.DB
}

func (s *BudgetService) Create(ctx context.Context, userID string, req budget.BudgetReq) (*database.Budget, error) {
	amount, walletID, period, categoryID, organizationID, err := s.validate(ctx, userID, &req)
	if err != nil {
		return nil, err
	}

	item := &database.Budget{
		Amount:         amount,
		WalletID:       walletID,
		Period:         period,
		CategoryID:     categoryID,
		OrganizationID: organizationID,
		UserID:         userID,
	}
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *BudgetService) Update(ctx context.Context, userID, id string, req budget.BudgetReq) (*database.Budget, error) {
	item, err := loadOwned[database.Budget](ctx, s.DB, userID, id)
	if err != nil {
		return nil, err
	}

	amount, walletID, period, categoryID, organizationID, err := s.validate(ctx, userID, &req)
	if err != nil {
		return nil, err
	}

	item.Amount = amount
	item.WalletID = walletID
	item.Period = period
	item.CategoryID = categoryID
	item.OrganizationID = organizationID
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *BudgetService) validate(ctx context.Context, userID string, req *budget.BudgetReq) (int64, string, database.BudgetPeriod, string, *string, error) {
	if req.Amount <= 0 {
		return 0, "", "", "", nil, Invalid("amount must be greater than 0")
	}

	walletID, err := ownedRequiredID(ctx, s.DB, &database.Wallet{}, userID, req.WalletID, "wallet_id")
	if err != nil {
		return 0, "", "", "", nil, err
	}
	categoryID, err := ownedRequiredID(ctx, s.DB, &database.Category{}, userID, req.CategoryID, "category_id")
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
		return 0, "", "", "", nil, Invalid("period must be monthly or yearly")
	}

	organizationID, err := validateOrganizationAccess(ctx, s.DB, userID, req.OrganizationID)
	if err != nil {
		return 0, "", "", "", nil, err
	}

	return req.Amount, walletID, period, categoryID, organizationID, nil
}
