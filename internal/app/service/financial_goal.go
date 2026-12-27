package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/financialgoal"
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FinancialGoalService struct {
	DB *gorm.DB
}

func (s *FinancialGoalService) Create(ctx context.Context, userID string, req financialgoal.FinancialGoalReq) (*database.FinancialGoal, error) {
	values, err := s.validate(ctx, userID, &req)
	if err != nil {
		return nil, err
	}
	values.UserID = userID

	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Create(values).Error; err != nil {
		return nil, err
	}
	return values, nil
}

func (s *FinancialGoalService) Update(ctx context.Context, userID, id string, req financialgoal.FinancialGoalReq) (*database.FinancialGoal, error) {
	item, err := loadOwned[database.FinancialGoal](ctx, s.DB, userID, id)
	if err != nil {
		return nil, err
	}

	values, err := s.validate(ctx, userID, &req)
	if err != nil {
		return nil, err
	}

	item.Name = values.Name
	item.TargetAmount = values.TargetAmount
	item.CurrentAmount = values.CurrentAmount
	item.Deadline = values.Deadline
	item.WalletID = values.WalletID
	item.OrganizationID = values.OrganizationID
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *FinancialGoalService) validate(ctx context.Context, userID string, req *financialgoal.FinancialGoalReq) (*database.FinancialGoal, error) {
	name, err := requiredString(req.Name, "name")
	if err != nil {
		return nil, err
	}
	if req.TargetAmount <= 0 {
		return nil, Invalid("target_amount must be greater than 0")
	}
	if req.CurrentAmount < 0 {
		return nil, Invalid("current_amount must not be negative")
	}

	walletID, err := ownedRequiredID(ctx, s.DB, &database.Wallet{}, userID, req.WalletID, "wallet_id")
	if err != nil {
		return nil, err
	}
	organizationID, err := validateOrganizationAccess(ctx, s.DB, userID, req.OrganizationID)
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
