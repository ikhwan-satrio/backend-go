package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/invitation"
	"backend-go/internal/httpx"
	"net/http"
	"net/mail"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const invitationStatusPending = "pending"

type InvitationController struct {
	DB *gorm.DB
}

func (c *InvitationController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var items []database.Invitation
	err := c.DB.WithContext(r.Context()).
		Where("organization_id IN (?)", organizationIDsForUser(r.Context(), c.DB, userID, roleOwner)).
		Find(&items).Error
	if err != nil {
		writeError(w, err, "load invitations")
		return
	}
	if items == nil {
		items = []database.Invitation{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":     "invitations loaded",
		"invitations": items,
	})
}

func (c *InvitationController) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.loadForOwner(r, userID)
	if err != nil {
		writeError(w, err, "load invitation")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":     "invitation loaded",
		"invitations": item,
	})
}

func (c *InvitationController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req invitation.InvitationReq
	if !decodeJSON(w, r, &req) {
		return
	}

	organizationID, err := requiredString(req.OrganizationID, "organization_id")
	if err != nil {
		writeError(w, err, "create invitation")
		return
	}
	owner, err := isOrganizationOwner(r.Context(), c.DB, userID, organizationID)
	if err != nil {
		writeError(w, err, "create invitation")
		return
	}
	if !owner {
		httpx.Error(w, http.StatusForbidden, "only organization owner can manage invitations")
		return
	}

	email, err := validateInvitationEmail(req.Email)
	if err != nil {
		writeError(w, err, "create invitation")
		return
	}
	role, err := validateInvitationRole(req.Role)
	if err != nil {
		writeError(w, err, "create invitation")
		return
	}
	status, err := validateInvitationStatus(req.Status, invitationStatusPending)
	if err != nil {
		writeError(w, err, "create invitation")
		return
	}
	if req.ExpiresAt.IsZero() {
		writeError(w, invalid("expires_at is required"), "create invitation")
		return
	}

	item := &database.Invitation{
		ID:             uuid.NewString(),
		OrganizationID: organizationID,
		Email:          email,
		Role:           role,
		Status:         status,
		ExpiresAt:      req.ExpiresAt,
		InviterID:      userID,
	}
	createRecord(w, r, c.DB, item, "invitations", "invitation")
}

func (c *InvitationController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.loadForOwner(r, userID)
	if err != nil {
		writeError(w, err, "load invitation")
		return
	}

	var req invitation.InvitationReq
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.OrganizationID != "" && req.OrganizationID != item.OrganizationID {
		writeError(w, invalid("organization_id cannot be changed"), "update invitation")
		return
	}

	email, err := validateInvitationEmail(req.Email)
	if err != nil {
		writeError(w, err, "update invitation")
		return
	}
	role, err := validateInvitationRole(req.Role)
	if err != nil {
		writeError(w, err, "update invitation")
		return
	}
	status, err := validateInvitationStatus(req.Status, "")
	if err != nil {
		writeError(w, err, "update invitation")
		return
	}
	if req.ExpiresAt.IsZero() {
		writeError(w, invalid("expires_at is required"), "update invitation")
		return
	}

	item.Email = email
	item.Role = role
	item.Status = status
	item.ExpiresAt = req.ExpiresAt
	updateRecord(w, r, c.DB, item, "invitations", "invitation")
}

func (c *InvitationController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.loadForOwner(r, userID)
	if err != nil {
		writeError(w, err, "load invitation")
		return
	}
	if err := c.DB.WithContext(r.Context()).Omit(clause.Associations).Delete(item).Error; err != nil {
		writeError(w, err, "delete invitation")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "invitation deleted",
	})
}

func (c *InvitationController) loadForOwner(r *http.Request, userID string) (*database.Invitation, error) {
	var item database.Invitation
	err := c.DB.WithContext(r.Context()).
		Where("id = ? AND organization_id IN (?)", chi.URLParam(r, "id"), organizationIDsForUser(r.Context(), c.DB, userID, roleOwner)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func validateInvitationEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", invalid("email is required")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", invalid("valid email is required")
	}
	return email, nil
}

func validateInvitationRole(raw *string) (*string, error) {
	role := optionalString(raw)
	if role == nil {
		return nil, nil
	}
	validated, err := validateRole(*role, "")
	if err != nil {
		return nil, err
	}
	return &validated, nil
}

func validateInvitationStatus(raw, fallback string) (string, error) {
	status := strings.ToLower(strings.TrimSpace(raw))
	if status == "" {
		status = fallback
	}
	switch status {
	case "pending", "accepted", "rejected", "canceled":
		return status, nil
	default:
		return "", invalid("status must be pending, accepted, rejected, or canceled")
	}
}
