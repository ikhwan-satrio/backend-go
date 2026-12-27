package financialgoal

import "time"

type FinancialGoalReq struct {
	Name           string     `json:"name"`
	TargetAmount   int64      `json:"target_amount"`
	CurrentAmount  int64      `json:"current_amount"`
	Deadline       *time.Time `json:"deadline"`
	WalletID       string     `json:"wallet_id"`
	OrganizationID *string    `json:"organization_id"`
}
