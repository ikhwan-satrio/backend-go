package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/wallet"
	"net/http"
	"strings"

	"gorm.io/gorm"
)

type WalletController struct {
	DB *gorm.DB
}

func (c *WalletController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req wallet.WalletReq
	if !decodeJSON(w, r, &req) {
		return
	}

	name, err := requiredString(req.Name, "name")
	if err != nil {
		writeError(w, err, "create wallet")
		return
	}
	walletType := strings.TrimSpace(req.Type)
	if walletType == "" {
		walletType = "cash"
	}
	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		currency = "IDR"
	}
	organizationID, err := validateOrganizationAccess(r.Context(), c.DB, userID, req.OrganizationID)
	if err != nil {
		writeError(w, err, "create wallet")
		return
	}

	item := &database.Wallet{
		Name:           name,
		Type:           walletType,
		Balance:        req.Balance,
		Currency:       currency,
		OrganizationID: organizationID,
		UserID:         userID,
	}
	createRecord(w, r, c.DB, item, "wallets", "wallet")
}

func (c *WalletController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := loadOwned[database.Wallet](r, c.DB, userID)
	if err != nil {
		writeError(w, err, "load wallet")
		return
	}

	var req wallet.WalletReq
	if !decodeJSON(w, r, &req) {
		return
	}

	name, err := requiredString(req.Name, "name")
	if err != nil {
		writeError(w, err, "update wallet")
		return
	}
	walletType := strings.TrimSpace(req.Type)
	if walletType == "" {
		walletType = "cash"
	}
	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		currency = "IDR"
	}
	organizationID, err := validateOrganizationAccess(r.Context(), c.DB, userID, req.OrganizationID)
	if err != nil {
		writeError(w, err, "update wallet")
		return
	}

	item.Name = name
	item.Type = walletType
	item.Balance = req.Balance
	item.Currency = currency
	item.OrganizationID = organizationID
	updateRecord(w, r, c.DB, item, "wallets", "wallet")
}
