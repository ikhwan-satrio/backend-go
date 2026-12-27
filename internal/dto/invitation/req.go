package invitation

import "time"

type InvitationReq struct {
	OrganizationID string    `json:"organization_id"`
	Email          string    `json:"email"`
	Role           *string   `json:"role"`
	Status         string    `json:"status"`
	ExpiresAt      time.Time `json:"expires_at"`
}
