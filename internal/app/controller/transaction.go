package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/config"
	"backend-go/internal/dto/transaction"
	"backend-go/internal/httpx"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const defaultExchangeRate int64 = 1_000_000

type TransactionController struct {
	DB        *gorm.DB
	AppConfig config.AppConfig
}

func (t *TransactionController) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var transactions []database.Transaction
	err := t.DB.WithContext(r.Context()).
		Where("user_id = ?", userID).
		Order("date DESC, created_at DESC").
		Find(&transactions).Error
	if err != nil {
		writeError(w, err, "load transactions")
		return
	}
	if transactions == nil {
		transactions = []database.Transaction{}
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":      "transactions loaded",
		"transactions": transactions,
	})
}

func (t *TransactionController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req transaction.TransactionReq
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.Amount <= 0 {
		writeError(w, invalid("amount must be greater than 0"), "create transaction")
		return
	}

	txType := database.TransactionType(strings.ToLower(strings.TrimSpace(req.Type)))
	switch txType {
	case database.TransactionIncome, database.TransactionExpense, database.TransactionTransfer:
	default:
		writeError(w, invalid("type must be income, expense, or transfer"), "create transaction")
		return
	}

	wallet, err := ownedTransactionWallet(r.Context(), t.DB, userID, req.WalletID, "wallet_id")
	if err != nil {
		writeError(w, err, "create transaction")
		return
	}

	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		currency = wallet.Currency
	}
	if currency != wallet.Currency {
		writeError(w, invalid("currency does not match wallet currency"), "create transaction")
		return
	}

	var toWallet *database.Wallet
	if txType == database.TransactionTransfer {
		if req.ToWalletID == nil || strings.TrimSpace(*req.ToWalletID) == "" {
			writeError(w, invalid("to_wallet_id is required for transfer"), "create transaction")
			return
		}
		toWallet, err = ownedTransactionWallet(r.Context(), t.DB, userID, *req.ToWalletID, "to_wallet_id")
		if err != nil {
			writeError(w, err, "create transaction")
			return
		}
		if toWallet.ID == wallet.ID {
			writeError(w, invalid("to_wallet_id must differ from wallet_id"), "create transaction")
			return
		}
		if toWallet.Currency != wallet.Currency {
			writeError(w, invalid("transfer wallets must use the same currency"), "create transaction")
			return
		}
	} else if req.ToWalletID != nil && strings.TrimSpace(*req.ToWalletID) != "" {
		writeError(w, invalid("to_wallet_id is only allowed for transfer"), "create transaction")
		return
	}

	categoryID, err := ownedOptionalID(r.Context(), t.DB, &database.Category{}, userID, req.CategoryID, "category_id")
	if err != nil {
		writeError(w, err, "create transaction")
		return
	}
	organizationID, err := validateOrganizationAccess(r.Context(), t.DB, userID, req.OrganizationID)
	if err != nil {
		writeError(w, err, "create transaction")
		return
	}

	exchangeRate := defaultExchangeRate
	if req.ExchangeRate != nil {
		if *req.ExchangeRate <= 0 {
			writeError(w, invalid("exchange_rate must be greater than 0"), "create transaction")
			return
		}
		exchangeRate = *req.ExchangeRate
	}
	if req.FromAmount != nil && *req.FromAmount <= 0 {
		writeError(w, invalid("from_amount must be greater than 0"), "create transaction")
		return
	}

	date := req.Date
	if date.IsZero() {
		date = time.Now()
	}
	description := optionalString(req.Description)

	if (txType == database.TransactionExpense || txType == database.TransactionTransfer) && wallet.Balance < req.Amount {
		writeError(w, invalid("insufficient wallet balance"), "create transaction")
		return
	}

	created := database.Transaction{}
	err = t.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		switch txType {
		case database.TransactionExpense:
			result := tx.Model(&database.Wallet{}).
				Where("id = ? AND user_id = ? AND balance >= ?", wallet.ID, userID, req.Amount).
				Update("balance", gorm.Expr("balance - ?", req.Amount))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return invalid("insufficient wallet balance")
			}
		case database.TransactionIncome:
			result := tx.Model(&database.Wallet{}).
				Where("id = ? AND user_id = ?", wallet.ID, userID).
				Update("balance", gorm.Expr("balance + ?", req.Amount))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return invalid("wallet_id not found")
			}
		case database.TransactionTransfer:
			result := tx.Model(&database.Wallet{}).
				Where("id = ? AND user_id = ? AND balance >= ?", wallet.ID, userID, req.Amount).
				Update("balance", gorm.Expr("balance - ?", req.Amount))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return invalid("insufficient wallet balance")
			}
			result = tx.Model(&database.Wallet{}).
				Where("id = ? AND user_id = ?", toWallet.ID, userID).
				Update("balance", gorm.Expr("balance + ?", req.Amount))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return invalid("to_wallet_id not found")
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
		writeError(w, err, "create transaction")
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message":      "transaction created",
		"transactions": &created,
	})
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
		return nil, invalid(field + " not found")
	}
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}
