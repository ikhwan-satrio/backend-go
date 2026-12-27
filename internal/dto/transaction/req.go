package transaction

import "time"

type TransactionReq struct {
	Amount         int64     `json:"amount"`
	Type           string    `json:"type"`
	Description    *string   `json:"description,omitempty"`
	Currency       string    `json:"currency,omitempty"`
	ExchangeRate   *int64    `json:"exchange_rate,omitempty"`
	Date           time.Time `json:"date,omitempty"`
	WalletID       string    `json:"wallet_id"`
	ToWalletID     *string   `json:"to_wallet_id,omitempty"`
	CategoryID     *string   `json:"category_id,omitempty"`
	FromAmount     *int64    `json:"from_amount,omitempty"`
	OrganizationID *string   `json:"organization_id,omitempty"`
}
