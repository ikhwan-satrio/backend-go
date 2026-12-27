package httpapi

import (
	"backend-go/internal/app/service"
	"backend-go/internal/httpx"
	"backend-go/internal/logging"
	"errors"
	"net/http"
	"strings"

	"gorm.io/gorm"
)

func WriteError(w http.ResponseWriter, err error, action string) {
	var validation *service.ValidationError
	var conflict *service.ConflictError
	var forbidden *service.ForbiddenError
	var unauthorized *service.UnauthorizedError
	var notFound *service.NotFoundError
	var internal *service.InternalError

	switch {
	case errors.As(err, &validation):
		httpx.Error(w, http.StatusBadRequest, validation.Message)
	case errors.As(err, &conflict):
		httpx.Error(w, http.StatusConflict, conflict.Message)
	case errors.As(err, &forbidden):
		httpx.Error(w, http.StatusForbidden, forbidden.Message)
	case errors.As(err, &unauthorized):
		httpx.Error(w, http.StatusUnauthorized, unauthorized.Message)
	case errors.As(err, &notFound):
		httpx.Error(w, http.StatusNotFound, notFound.Message)
	case errors.Is(err, gorm.ErrRecordNotFound):
		httpx.Error(w, http.StatusNotFound, "not found")
	case isUniqueViolation(err):
		httpx.Error(w, http.StatusConflict, "resource already exists")
	case errors.As(err, &internal):
		logging.App.Errorf("failed to %s: %v", action, internal.Err)
		httpx.Error(w, http.StatusInternalServerError, internal.Message)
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
