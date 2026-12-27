package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/httpx"
	"backend-go/internal/logging"
	"backend-go/internal/middleware"
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	roleOwner  = "owner"
	roleAdmin  = "admin"
	roleMember = "member"
)

type validationError struct {
	message string
}

func (e validationError) Error() string {
	return e.message
}

func invalid(message string) error {
	return validationError{message: message}
}

func writeError(w http.ResponseWriter, err error, action string) {
	var validation validationError
	switch {
	case errors.As(err, &validation):
		httpx.Error(w, http.StatusBadRequest, validation.message)
	case errors.Is(err, gorm.ErrRecordNotFound):
		httpx.Error(w, http.StatusNotFound, "not found")
	case isUniqueViolation(err):
		httpx.Error(w, http.StatusConflict, "resource already exists")
	default:
		logging.App.Errorf("failed to %s: %v", action, err)
		httpx.Error(w, http.StatusInternalServerError, "failed to "+action)
	}
}

func isUniqueViolation(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique constraint") ||
		strings.Contains(message, "duplicate key") ||
		strings.Contains(message, "unique failed")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := httpx.DecodeJSON(w, r, dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return false
	}
	return true
}

func requestUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID == "" {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}
	return userID, true
}

func requiredString(value, field string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", invalid(field + " is required")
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
		return nil, invalid("organization not found or access denied")
	}
	return trimmed, nil
}

func ownedRequiredID(ctx context.Context, db *gorm.DB, model any, userID, rawID, field string) (string, error) {
	id := strings.TrimSpace(rawID)
	if id == "" {
		return "", invalid(field + " is required")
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
		return invalid(field + " not found")
	}
	return nil
}

func validateRole(rawRole string, fallback string) (string, error) {
	role := strings.ToLower(strings.TrimSpace(rawRole))
	if role == "" {
		role = fallback
	}
	switch role {
	case roleOwner, roleAdmin, roleMember:
		return role, nil
	default:
		return "", invalid("role must be owner, admin, or member")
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
		Where("organization_id = ? AND user_id = ? AND role = ?", organizationID, userID, roleOwner).
		Count(&count).Error
	return count > 0, err
}

func loadOwned[T any](r *http.Request, db *gorm.DB, userID string) (*T, error) {
	var item T
	err := db.WithContext(r.Context()).
		Where("user_id = ? AND id = ?", userID, chi.URLParam(r, "id")).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func createRecord[T any](w http.ResponseWriter, r *http.Request, db *gorm.DB, item *T, responseKey, singular string) {
	if err := db.WithContext(r.Context()).Omit(clause.Associations).Create(item).Error; err != nil {
		writeError(w, err, "create "+singular)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message":   singular + " created",
		responseKey: item,
	})
}

func updateRecord[T any](w http.ResponseWriter, r *http.Request, db *gorm.DB, item *T, responseKey, singular string) {
	if err := db.WithContext(r.Context()).Omit(clause.Associations).Save(item).Error; err != nil {
		writeError(w, err, "update "+singular)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":   singular + " updated",
		responseKey: item,
	})
}

func RegisterUserCRUD[T any](r chi.Router, db *gorm.DB, collection, responseKey, singular string, create, update http.HandlerFunc) {
	r.Route("/"+collection, func(r chi.Router) {
		r.Get("/", listOwned[T](db, responseKey))
		r.Post("/", create)
		r.Get("/{id}", getOwned[T](db, responseKey, singular))
		r.Put("/{id}", update)
		r.Delete("/{id}", deleteOwned[T](db, singular))
	})
}

func listOwned[T any](db *gorm.DB, responseKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requestUserID(w, r)
		if !ok {
			return
		}

		var items []T
		if err := db.WithContext(r.Context()).Where("user_id = ?", userID).Find(&items).Error; err != nil {
			writeError(w, err, "load "+responseKey)
			return
		}
		if items == nil {
			items = []T{}
		}
		httpx.JSON(w, http.StatusOK, map[string]any{
			"message":   responseKey + " loaded",
			responseKey: items,
		})
	}
}

func getOwned[T any](db *gorm.DB, responseKey, singular string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requestUserID(w, r)
		if !ok {
			return
		}

		item, err := loadOwned[T](r, db, userID)
		if err != nil {
			writeError(w, err, "load "+singular)
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{
			"message":   singular + " loaded",
			responseKey: item,
		})
	}
}

func deleteOwned[T any](db *gorm.DB, singular string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requestUserID(w, r)
		if !ok {
			return
		}

		result := db.WithContext(r.Context()).
			Where("user_id = ? AND id = ?", userID, chi.URLParam(r, "id")).
			Delete(new(T))
		if result.Error != nil {
			writeError(w, result.Error, "delete "+singular)
			return
		}
		if result.RowsAffected == 0 {
			httpx.Error(w, http.StatusNotFound, "not found")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{
			"message": singular + " deleted",
		})
	}
}
