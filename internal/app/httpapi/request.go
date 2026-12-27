package httpapi

import (
	"backend-go/internal/httpx"
	"backend-go/internal/middleware"
	"net/http"
)

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := httpx.DecodeJSON(w, r, dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return false
	}
	return true
}

func RequestUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok || userID == "" {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}
	return userID, true
}
