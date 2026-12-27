package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/member"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MemberController struct {
	DB *gorm.DB
}

func (c *MemberController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var items []database.Member
	err := c.DB.WithContext(r.Context()).
		Where("organization_id IN (?)", organizationIDsForUser(r.Context(), c.DB, userID)).
		Find(&items).Error
	if err != nil {
		writeError(w, err, "load members")
		return
	}
	if items == nil {
		items = []database.Member{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "members loaded",
		"members": items,
	})
}

func (c *MemberController) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var item database.Member
	err := c.DB.WithContext(r.Context()).
		Where("id = ? AND organization_id IN (?)", chi.URLParam(r, "id"), organizationIDsForUser(r.Context(), c.DB, userID)).
		First(&item).Error
	if err != nil {
		writeError(w, err, "load member")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "member loaded",
		"members": &item,
	})
}

func (c *MemberController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	var req member.MemberReq
	if !decodeJSON(w, r, &req) {
		return
	}

	organizationID, err := requiredString(req.OrganizationID, "organization_id")
	if err != nil {
		writeError(w, err, "create member")
		return
	}
	targetUserID, err := requiredString(req.UserID, "user_id")
	if err != nil {
		writeError(w, err, "create member")
		return
	}
	role, err := validateRole(req.Role, roleMember)
	if err != nil {
		writeError(w, err, "create member")
		return
	}

	owner, err := isOrganizationOwner(r.Context(), c.DB, userID, organizationID)
	if err != nil {
		writeError(w, err, "create member")
		return
	}
	if !owner {
		httpx.Error(w, http.StatusForbidden, "only organization owner can manage members")
		return
	}

	var userCount int64
	if err := c.DB.WithContext(r.Context()).
		Model(&database.User{}).
		Where("id = ?", targetUserID).
		Count(&userCount).Error; err != nil {
		writeError(w, err, "create member")
		return
	}
	if userCount == 0 {
		writeError(w, invalid("user_id not found"), "create member")
		return
	}

	var duplicate int64
	if err := c.DB.WithContext(r.Context()).
		Model(&database.Member{}).
		Where("organization_id = ? AND user_id = ?", organizationID, targetUserID).
		Count(&duplicate).Error; err != nil {
		writeError(w, err, "create member")
		return
	}
	if duplicate > 0 {
		httpx.Error(w, http.StatusConflict, "user is already a member of this organization")
		return
	}

	item := &database.Member{
		ID:             uuid.NewString(),
		OrganizationID: organizationID,
		UserID:         targetUserID,
		Role:           role,
	}
	createRecord(w, r, c.DB, item, "members", "member")
}

func (c *MemberController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.loadForOwner(r, userID)
	if err != nil {
		writeError(w, err, "load member")
		return
	}

	var req member.MemberReq
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.OrganizationID != "" && req.OrganizationID != item.OrganizationID {
		writeError(w, invalid("organization_id cannot be changed"), "update member")
		return
	}
	if req.UserID != "" && req.UserID != item.UserID {
		writeError(w, invalid("user_id cannot be changed"), "update member")
		return
	}
	role, err := validateRole(req.Role, "")
	if err != nil {
		writeError(w, err, "update member")
		return
	}

	if item.Role == roleOwner && role != roleOwner {
		var otherOwners int64
		if err := c.DB.WithContext(r.Context()).
			Model(&database.Member{}).
			Where("organization_id = ? AND role = ? AND id <> ?", item.OrganizationID, roleOwner, item.ID).
			Count(&otherOwners).Error; err != nil {
			writeError(w, err, "update member")
			return
		}
		if otherOwners == 0 {
			writeError(w, invalid("organization must have at least one owner"), "update member")
			return
		}
	}

	item.Role = role
	updateRecord(w, r, c.DB, item, "members", "member")
}

func (c *MemberController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := requestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.loadForOwner(r, userID)
	if err != nil {
		writeError(w, err, "load member")
		return
	}

	if item.Role == roleOwner {
		var otherOwners int64
		if err := c.DB.WithContext(r.Context()).
			Model(&database.Member{}).
			Where("organization_id = ? AND role = ? AND id <> ?", item.OrganizationID, roleOwner, item.ID).
			Count(&otherOwners).Error; err != nil {
			writeError(w, err, "delete member")
			return
		}
		if otherOwners == 0 {
			writeError(w, invalid("organization must have at least one owner"), "delete member")
			return
		}
	}

	if err := c.DB.WithContext(r.Context()).Omit(clause.Associations).Delete(item).Error; err != nil {
		writeError(w, err, "delete member")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "member deleted",
	})
}

func (c *MemberController) loadForOwner(r *http.Request, userID string) (*database.Member, error) {
	var item database.Member
	err := c.DB.WithContext(r.Context()).
		Where("id = ? AND organization_id IN (?)", chi.URLParam(r, "id"), organizationIDsForUser(r.Context(), c.DB, userID, roleOwner)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}
