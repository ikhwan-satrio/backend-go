package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/recurringtransaction"
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RecurringTransactionService struct {
	DB *gorm.DB
}

func (s *RecurringTransactionService) Create(ctx context.Context, userID string, req recurringtransaction.RecurringTransactionReq) (*database.RecurringTransaction, error) {
	values, err := s.validate(ctx, userID, &req)
	if err != nil {
		return nil, err
	}
	values.UserID = userID
	values.IsActive = true
	if req.IsActive != nil {
		values.IsActive = *req.IsActive
	}

	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Create(values).Error; err != nil {
		return nil, err
	}
	return values, nil
}

func (s *RecurringTransactionService) Update(ctx context.Context, userID, id string, req recurringtransaction.RecurringTransactionReq) (*database.RecurringTransaction, error) {
	item, err := loadOwned[database.RecurringTransaction](ctx, s.DB, userID, id)
	if err != nil {
		return nil, err
	}

	values, err := s.validate(ctx, userID, &req)
	if err != nil {
		return nil, err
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
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *RecurringTransactionService) validate(ctx context.Context, userID string, req *recurringtransaction.RecurringTransactionReq) (*database.RecurringTransaction, error) {
	if req.Amount <= 0 {
		return nil, Invalid("amount must be greater than 0")
	}

	txType := database.TransactionType(strings.TrimSpace(req.Type))
	switch txType {
	case database.TransactionIncome, database.TransactionExpense, database.TransactionTransfer:
	default:
		return nil, Invalid("type must be income, expense, or transfer")
	}

	frequency := database.RecurringFrequency(strings.ToLower(strings.TrimSpace(req.Frequency)))
	switch frequency {
	case database.FrequencyDaily, database.FrequencyWeekly, database.FrequencyMonthly, database.FrequencyYearly:
	default:
		return nil, Invalid("frequency must be daily, weekly, monthly, or yearly")
	}

	if req.StartDate.IsZero() {
		return nil, Invalid("start_date is required")
	}
	if req.NextRunDate.IsZero() {
		return nil, Invalid("next_run_date is required")
	}

	walletID, err := ownedRequiredID(ctx, s.DB, &database.Wallet{}, userID, req.WalletID, "wallet_id")
	if err != nil {
		return nil, err
	}
	toWalletID, err := ownedOptionalID(ctx, s.DB, &database.Wallet{}, userID, req.ToWalletID, "to_wallet_id")
	if err != nil {
		return nil, err
	}
	if txType == database.TransactionTransfer && (toWalletID == nil || *toWalletID == walletID) {
		return nil, Invalid("transfer requires a different to_wallet_id")
	}
	categoryID, err := ownedOptionalID(ctx, s.DB, &database.Category{}, userID, req.CategoryID, "category_id")
	if err != nil {
		return nil, err
	}
	organizationID, err := validateOrganizationAccess(ctx, s.DB, userID, req.OrganizationID)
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
