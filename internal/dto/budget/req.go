package budget

type BudgetReq struct {
	Amount         int64   `json:"amount"`
	WalletID       string  `json:"wallet_id"`
	Period         string  `json:"period"`
	CategoryID     string  `json:"category_id"`
	OrganizationID *string `json:"organization_id"`
}
