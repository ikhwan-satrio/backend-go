package recurringtransaction

import "time"

type RecurringTransactionReq struct {
	Amount         int64      `json:"amount"`
	Type           string     `json:"type"`
	Description    *string    `json:"description"`
	Frequency      string     `json:"frequency"`
	StartDate      time.Time  `json:"start_date"`
	NextRunDate    time.Time  `json:"next_run_date"`
	LastRunDate    *time.Time `json:"last_run_date"`
	WalletID       string     `json:"wallet_id"`
	ToWalletID     *string    `json:"to_wallet_id"`
	CategoryID     *string    `json:"category_id"`
	OrganizationID *string    `json:"organization_id"`
	IsActive       *bool      `json:"is_active"`
}
