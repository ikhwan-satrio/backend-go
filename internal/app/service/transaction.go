package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/transaction"
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const defaultExchangeRate int64 = 1_000_000

type TransactionService struct {
	DB *gorm.DB
}

func (s *TransactionService) List(ctx context.Context, userID string) ([]database.Transaction, error) {
	var transactions []database.Transaction
	err := s.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("date DESC, created_at DESC").
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	if transactions == nil {
		transactions = []database.Transaction{}
	}
	return transactions, nil
}

func (s *TransactionService) Create(ctx context.Context, userID string, req transaction.TransactionReq) (*database.Transaction, error) {
	if req.Amount <= 0 {
		return nil, Invalid("amount must be greater than 0")
	}

	txType := database.TransactionType(strings.ToLower(strings.TrimSpace(req.Type)))
	switch txType {
	case database.TransactionIncome, database.TransactionExpense, database.TransactionTransfer:
	default:
		return nil, Invalid("type must be income, expense, or transfer")
	}

	wallet, err := ownedTransactionWallet(ctx, s.DB, userID, req.WalletID, "wallet_id")
	if err != nil {
		return nil, err
	}

	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		currency = wallet.Currency
	}
	if currency != wallet.Currency {
		return nil, Invalid("currency does not match wallet currency")
	}

	var toWallet *database.Wallet
	if txType == database.TransactionTransfer {
		if req.ToWalletID == nil || strings.TrimSpace(*req.ToWalletID) == "" {
			return nil, Invalid("to_wallet_id is required for transfer")
		}
		toWallet, err = ownedTransactionWallet(ctx, s.DB, userID, *req.ToWalletID, "to_wallet_id")
		if err != nil {
			return nil, err
		}
		if toWallet.ID == wallet.ID {
			return nil, Invalid("to_wallet_id must differ from wallet_id")
		}
		if toWallet.Currency != wallet.Currency {
			return nil, Invalid("transfer wallets must use the same currency")
		}
	} else if req.ToWalletID != nil && strings.TrimSpace(*req.ToWalletID) != "" {
		return nil, Invalid("to_wallet_id is only allowed for transfer")
	}

	categoryID, err := ownedOptionalID(ctx, s.DB, &database.Category{}, userID, req.CategoryID, "category_id")
	if err != nil {
		return nil, err
	}
	organizationID, err := validateOrganizationAccess(ctx, s.DB, userID, req.OrganizationID)
	if err != nil {
		return nil, err
	}

	exchangeRate := defaultExchangeRate
	if req.ExchangeRate != nil {
		if *req.ExchangeRate <= 0 {
			return nil, Invalid("exchange_rate must be greater than 0")
		}
		exchangeRate = *req.ExchangeRate
	}
	if req.FromAmount != nil && *req.FromAmount <= 0 {
		return nil, Invalid("from_amount must be greater than 0")
	}

	date := req.Date
	if date.IsZero() {
		date = time.Now()
	}
	description := optionalString(req.Description)

	if (txType == database.TransactionExpense || txType == database.TransactionTransfer) && wallet.Balance < req.Amount {
		return nil, Invalid("insufficient wallet balance")
	}

	created := database.Transaction{}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		switch txType {
		case database.TransactionExpense:
			result := tx.Model(&database.Wallet{}).
				Where("id = ? AND user_id = ? AND balance >= ?", wallet.ID, userID, req.Amount).
				Update("balance", gorm.Expr("balance - ?", req.Amount))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return Invalid("insufficient wallet balance")
			}
		case database.TransactionIncome:
			result := tx.Model(&database.Wallet{}).
				Where("id = ? AND user_id = ?", wallet.ID, userID).
				Update("balance", gorm.Expr("balance + ?", req.Amount))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return Invalid("wallet_id not found")
			}
		case database.TransactionTransfer:
			result := tx.Model(&database.Wallet{}).
				Where("id = ? AND user_id = ? AND balance >= ?", wallet.ID, userID, req.Amount).
				Update("balance", gorm.Expr("balance - ?", req.Amount))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return Invalid("insufficient wallet balance")
			}
			result = tx.Model(&database.Wallet{}).
				Where("id = ? AND user_id = ?", toWallet.ID, userID).
				Update("balance", gorm.Expr("balance + ?", req.Amount))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return Invalid("to_wallet_id not found")
			}
		}

		var afterBalance int64
		if err := tx.Model(&database.Wallet{}).
			Select("balance").
			Where("id = ? AND user_id = ?", wallet.ID, userID).
			Scan(&afterBalance).Error; err != nil {
			return err
		}
		afterText := strconv.FormatInt(afterBalance, 10)
		var toWalletID *string
		if toWallet != nil {
			id := toWallet.ID
			toWalletID = &id
		}

		created = database.Transaction{
			Amount:           req.Amount,
			Type:             txType,
			Description:      description,
			Currency:         currency,
			ExchangeRate:     exchangeRate,
			Date:             date,
			WalletID:         wallet.ID,
			ToWalletID:       toWalletID,
			CategoryID:       categoryID,
			FromAmount:       req.FromAmount,
			AfterTransaction: &afterText,
			UserID:           userID,
			OrganizationID:   organizationID,
		}
		return tx.Omit(clause.Associations).Create(&created).Error
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func ownedTransactionWallet(ctx context.Context, db *gorm.DB, userID, rawID, field string) (*database.Wallet, error) {
	id, err := requiredString(rawID, field)
	if err != nil {
		return nil, err
	}

	var wallet database.Wallet
	err = db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&wallet).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, Invalid(field + " not found")
	}
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}
