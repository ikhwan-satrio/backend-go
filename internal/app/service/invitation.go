package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/invitation"
	"context"
	"net/mail"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const invitationStatusPending = "pending"

type InvitationService struct {
	DB *gorm.DB
}

func (s *InvitationService) List(ctx context.Context, userID string) ([]database.Invitation, error) {
	var items []database.Invitation
	err := s.DB.WithContext(ctx).
		Where("organization_id IN (?)", organizationIDsForUser(ctx, s.DB, userID, RoleOwner)).
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []database.Invitation{}
	}
	return items, nil
}

func (s *InvitationService) Get(ctx context.Context, userID, id string) (*database.Invitation, error) {
	return s.loadForOwner(ctx, userID, id)
}

func (s *InvitationService) Create(ctx context.Context, userID string, req invitation.InvitationReq) (*database.Invitation, error) {
	organizationID, err := requiredString(req.OrganizationID, "organization_id")
	if err != nil {
		return nil, err
	}
	owner, err := isOrganizationOwner(ctx, s.DB, userID, organizationID)
	if err != nil {
		return nil, err
	}
	if !owner {
		return nil, Forbidden("only organization owner can manage invitations")
	}

	email, err := validateInvitationEmail(req.Email)
	if err != nil {
		return nil, err
	}
	role, err := validateInvitationRole(req.Role)
	if err != nil {
		return nil, err
	}
	status, err := validateInvitationStatus(req.Status, invitationStatusPending)
	if err != nil {
		return nil, err
	}
	if req.ExpiresAt.IsZero() {
		return nil, Invalid("expires_at is required")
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
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *InvitationService) Update(ctx context.Context, userID, id string, req invitation.InvitationReq) (*database.Invitation, error) {
	item, err := s.loadForOwner(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if req.OrganizationID != "" && req.OrganizationID != item.OrganizationID {
		return nil, Invalid("organization_id cannot be changed")
	}

	email, err := validateInvitationEmail(req.Email)
	if err != nil {
		return nil, err
	}
	role, err := validateInvitationRole(req.Role)
	if err != nil {
		return nil, err
	}
	status, err := validateInvitationStatus(req.Status, "")
	if err != nil {
		return nil, err
	}
	if req.ExpiresAt.IsZero() {
		return nil, Invalid("expires_at is required")
	}

	item.Email = email
	item.Role = role
	item.Status = status
	item.ExpiresAt = req.ExpiresAt
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *InvitationService) Delete(ctx context.Context, userID, id string) error {
	item, err := s.loadForOwner(ctx, userID, id)
	if err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Omit(clause.Associations).Delete(item).Error
}

func (s *InvitationService) loadForOwner(ctx context.Context, userID, id string) (*database.Invitation, error) {
	var item database.Invitation
	err := s.DB.WithContext(ctx).
		Where("id = ? AND organization_id IN (?)", id, organizationIDsForUser(ctx, s.DB, userID, RoleOwner)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func validateInvitationEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", Invalid("email is required")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", Invalid("valid email is required")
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
		return "", Invalid("status must be pending, accepted, rejected, or canceled")
	}
}
