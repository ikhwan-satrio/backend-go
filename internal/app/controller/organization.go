package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/organization"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrganizationController struct {
	DB *gorm.DB
}

func (c *OrganizationController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var items []database.Organization
	err := c.DB.WithContext(r.Context()).
		Where("id IN (?)", organizationIDsForUser(r.Context(), c.DB, userID)).
		Find(&items).Error
	if err != nil {
		writeError(w, err, "load organizations")
		return
	}
	if items == nil {
		items = []database.Organization{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":       "organizations loaded",
		"organizations": items,
	})
}

func (c *OrganizationController) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.loadForMember(r, userID)
	if err != nil {
		writeError(w, err, "load organization")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":       "organization loaded",
		"organizations": item,
	})
}

func (c *OrganizationController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req organization.OrganizationReq
	if !decodeJSON(w, r, &req) {
		return
	}

	name, slug, err := validateOrganizationRequest(req)
	if err != nil {
		writeError(w, err, "create organization")
		return
	}

	var existing int64
	if err := c.DB.WithContext(r.Context()).
		Model(&database.Organization{}).
		Where("slug = ?", slug).
		Count(&existing).Error; err != nil {
		writeError(w, err, "create organization")
		return
	}
	if existing > 0 {
		httpx.Error(w, http.StatusConflict, "slug already in use")
		return
	}

	item := database.Organization{
		ID:       uuid.NewString(),
		Name:     name,
		Slug:     slug,
		Logo:     optionalString(req.Logo),
		Metadata: optionalString(req.Metadata),
	}
	err = c.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(&item).Error; err != nil {
			return err
		}
		return tx.Omit(clause.Associations).Create(&database.Member{
			ID:             uuid.NewString(),
			OrganizationID: item.ID,
			UserID:         userID,
			Role:           roleOwner,
		}).Error
	})
	if err != nil {
		writeError(w, err, "create organization")
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message":       "organization created",
		"organizations": &item,
	})
}

func (c *OrganizationController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.loadForOwner(r, userID)
	if err != nil {
		writeError(w, err, "load organization")
		return
	}

	var req organization.OrganizationReq
	if !decodeJSON(w, r, &req) {
		return
	}

	name, slug, err := validateOrganizationRequest(req)
	if err != nil {
		writeError(w, err, "update organization")
		return
	}

	var existing int64
	if err := c.DB.WithContext(r.Context()).
		Model(&database.Organization{}).
		Where("slug = ? AND id <> ?", slug, item.ID).
		Count(&existing).Error; err != nil {
		writeError(w, err, "update organization")
		return
	}
	if existing > 0 {
		httpx.Error(w, http.StatusConflict, "slug already in use")
		return
	}

	item.Name = name
	item.Slug = slug
	item.Logo = optionalString(req.Logo)
	item.Metadata = optionalString(req.Metadata)
	updateRecord(w, r, c.DB, item, "organizations", "organization")
}

func (c *OrganizationController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.loadForOwner(r, userID)
	if err != nil {
		writeError(w, err, "load organization")
		return
	}
	if err := c.DB.WithContext(r.Context()).Omit(clause.Associations).Delete(item).Error; err != nil {
		writeError(w, err, "delete organization")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "organization deleted",
	})
}

func (c *OrganizationController) loadForMember(r *http.Request, userID string) (*database.Organization, error) {
	var item database.Organization
	err := c.DB.WithContext(r.Context()).
		Where("id = ? AND id IN (?)", chi.URLParam(r, "id"), organizationIDsForUser(r.Context(), c.DB, userID)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (c *OrganizationController) loadForOwner(r *http.Request, userID string) (*database.Organization, error) {
	var item database.Organization
	err := c.DB.WithContext(r.Context()).
		Where("id = ? AND id IN (?)", chi.URLParam(r, "id"), organizationIDsForUser(r.Context(), c.DB, userID, roleOwner)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func validateOrganizationRequest(req organization.OrganizationReq) (string, string, error) {
	name, err := requiredString(req.Name, "name")
	if err != nil {
		return "", "", err
	}
	slug, err := requiredString(req.Slug, "slug")
	if err != nil {
		return "", "", err
	}
	return name, slug, nil
}
