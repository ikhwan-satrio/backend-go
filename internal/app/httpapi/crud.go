package httpapi

import (
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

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
		userID, ok := RequestUserID(w, r)
		if !ok {
			return
		}

		var items []T
		if err := db.WithContext(r.Context()).Where("user_id = ?", userID).Find(&items).Error; err != nil {
			WriteError(w, err, "load "+responseKey)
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
		userID, ok := RequestUserID(w, r)
		if !ok {
			return
		}

		var item T
		err := db.WithContext(r.Context()).
			Where("user_id = ? AND id = ?", userID, chi.URLParam(r, "id")).
			First(&item).Error
		if err != nil {
			WriteError(w, err, "load "+singular)
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{
			"message":   singular + " loaded",
			responseKey: &item,
		})
	}
}

func deleteOwned[T any](db *gorm.DB, singular string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := RequestUserID(w, r)
		if !ok {
			return
		}

		result := db.WithContext(r.Context()).
			Where("user_id = ? AND id = ?", userID, chi.URLParam(r, "id")).
			Delete(new(T))
		if result.Error != nil {
			WriteError(w, result.Error, "delete "+singular)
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
