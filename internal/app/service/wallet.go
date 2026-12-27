package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/wallet"
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WalletService struct {
	DB *gorm.DB
}

func (s *WalletService) Create(ctx context.Context, userID string, req wallet.WalletReq) (*database.Wallet, error) {
	name, err := requiredString(req.Name, "name")
	if err != nil {
		return nil, err
	}
	walletType := strings.TrimSpace(req.Type)
	if walletType == "" {
		walletType = "cash"
	}
	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		currency = "IDR"
	}
	organizationID, err := validateOrganizationAccess(ctx, s.DB, userID, req.OrganizationID)
	if err != nil {
		return nil, err
	}

	item := &database.Wallet{
		Name:           name,
		Type:           walletType,
		Balance:        req.Balance,
		Currency:       currency,
		OrganizationID: organizationID,
		UserID:         userID,
	}
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *WalletService) Update(ctx context.Context, userID, id string, req wallet.WalletReq) (*database.Wallet, error) {
	item, err := loadOwned[database.Wallet](ctx, s.DB, userID, id)
	if err != nil {
		return nil, err
	}

	name, err := requiredString(req.Name, "name")
	if err != nil {
		return nil, err
	}
	walletType := strings.TrimSpace(req.Type)
	if walletType == "" {
		walletType = "cash"
	}
	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		currency = "IDR"
	}
	organizationID, err := validateOrganizationAccess(ctx, s.DB, userID, req.OrganizationID)
	if err != nil {
		return nil, err
	}

	item.Name = name
	item.Type = walletType
	item.Balance = req.Balance
	item.Currency = currency
	item.OrganizationID = organizationID
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}
