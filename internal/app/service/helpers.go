package service

import (
	"backend-go/internal/app/database"
	"context"
	"strings"

	"gorm.io/gorm"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

func requiredString(value, field string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", Invalid(field + " is required")
	}
	return value, nil
}

func optionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func validateOrganizationAccess(ctx context.Context, db *gorm.DB, userID string, organizationID *string) (*string, error) {
	trimmed := optionalString(organizationID)
	if trimmed == nil {
		return nil, nil
	}

	var count int64
	if err := db.WithContext(ctx).
		Model(&database.Member{}).
		Where("organization_id = ? AND user_id = ?", *trimmed, userID).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, Invalid("organization not found or access denied")
	}
	return trimmed, nil
}

func ownedRequiredID(ctx context.Context, db *gorm.DB, model any, userID, rawID, field string) (string, error) {
	id := strings.TrimSpace(rawID)
	if id == "" {
		return "", Invalid(field + " is required")
	}
	if err := ensureOwnedID(ctx, db, model, userID, id, field); err != nil {
		return "", err
	}
	return id, nil
}

func ownedOptionalID(ctx context.Context, db *gorm.DB, model any, userID string, rawID *string, field string) (*string, error) {
	id := optionalString(rawID)
	if id == nil {
		return nil, nil
	}
	if err := ensureOwnedID(ctx, db, model, userID, *id, field); err != nil {
		return nil, err
	}
	return id, nil
}

func ensureOwnedID(ctx context.Context, db *gorm.DB, model any, userID, id, field string) error {
	var count int64
	if err := db.WithContext(ctx).
		Model(model).
		Where("id = ? AND user_id = ?", id, userID).
		Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return Invalid(field + " not found")
	}
	return nil
}

func validateRole(rawRole string, fallback string) (string, error) {
	role := strings.ToLower(strings.TrimSpace(rawRole))
	if role == "" {
		role = fallback
	}
	switch role {
	case RoleOwner, RoleAdmin, RoleMember:
		return role, nil
	default:
		return "", Invalid("role must be owner, admin, or member")
	}
}

func organizationIDsForUser(ctx context.Context, db *gorm.DB, userID string, roles ...string) *gorm.DB {
	query := db.WithContext(ctx).
		Table("member").
		Select("organization_id").
		Where("user_id = ?", userID)
	if len(roles) > 0 {
		query = query.Where("role IN ?", roles)
	}
	return query
}

func isOrganizationOwner(ctx context.Context, db *gorm.DB, userID, organizationID string) (bool, error) {
	var count int64
	err := db.WithContext(ctx).
		Model(&database.Member{}).
		Where("organization_id = ? AND user_id = ? AND role = ?", organizationID, userID, RoleOwner).
		Count(&count).Error
	return count > 0, err
}

func loadOwned[T any](ctx context.Context, db *gorm.DB, userID, id string) (*T, error) {
	var item T
	err := db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, id).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}
