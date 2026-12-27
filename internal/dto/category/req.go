package category

type CategoryReq struct {
	Name           string  `json:"name"`
	Icon           *string `json:"icon"`
	Type           string  `json:"type"`
	OrganizationID *string `json:"organization_id"`
}
