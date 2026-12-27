package wallet

type WalletReq struct {
	Name           string  `json:"name"`
	Type           string  `json:"type"`
	Balance        int64   `json:"balance"`
	Currency       string  `json:"currency"`
	OrganizationID *string `json:"organization_id"`
}
