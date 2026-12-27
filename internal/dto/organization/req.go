package organization

type OrganizationReq struct {
	Name     string  `json:"name"`
	Slug     string  `json:"slug"`
	Logo     *string `json:"logo"`
	Metadata *string `json:"metadata"`
}
