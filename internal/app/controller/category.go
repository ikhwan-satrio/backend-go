package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/category"
	"net/http"

	"gorm.io/gorm"
)

type CategoryController struct {
	DB *gorm.DB
}

func (c *CategoryController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req category.CategoryReq
	if !decodeJSON(w, r, &req) {
		return
	}

	name, err := requiredString(req.Name, "name")
	if err != nil {
		writeError(w, err, "create category")
		return
	}
	categoryType, err := requiredString(req.Type, "type")
	if err != nil {
		writeError(w, err, "create category")
		return
	}
	organizationID, err := validateOrganizationAccess(r.Context(), c.DB, userID, req.OrganizationID)
	if err != nil {
		writeError(w, err, "create category")
		return
	}

	item := &database.Category{
		Name:           name,
		Icon:           optionalString(req.Icon),
		Type:           categoryType,
		OrganizationID: organizationID,
		UserID:         userID,
	}
	createRecord(w, r, c.DB, item, "categories", "category")
}

func (c *CategoryController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := loadOwned[database.Category](r, c.DB, userID)
	if err != nil {
		writeError(w, err, "load category")
		return
	}

	var req category.CategoryReq
	if !decodeJSON(w, r, &req) {
		return
	}

	name, err := requiredString(req.Name, "name")
	if err != nil {
		writeError(w, err, "update category")
		return
	}
	categoryType, err := requiredString(req.Type, "type")
	if err != nil {
		writeError(w, err, "update category")
		return
	}
	organizationID, err := validateOrganizationAccess(r.Context(), c.DB, userID, req.OrganizationID)
	if err != nil {
		writeError(w, err, "update category")
		return
	}

	item.Name = name
	item.Icon = optionalString(req.Icon)
	item.Type = categoryType
	item.OrganizationID = organizationID
	updateRecord(w, r, c.DB, item, "categories", "category")
}
