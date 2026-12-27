package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/dto/organization"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type OrganizationController struct {
	Service *service.OrganizationService
}

func (c *OrganizationController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	items, err := c.Service.List(r.Context(), userID)
	if err != nil {
		httpapi.WriteError(w, err, "load organizations")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":       "organizations loaded",
		"organizations": items,
	})
}

func (c *OrganizationController) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.Service.Get(r.Context(), userID, chi.URLParam(r, "id"))
	if err != nil {
		httpapi.WriteError(w, err, "load organization")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":       "organization loaded",
		"organizations": item,
	})
}

func (c *OrganizationController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req organization.OrganizationReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Create(r.Context(), userID, req)
	if err != nil {
		httpapi.WriteError(w, err, "create organization")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message":       "organization created",
		"organizations": item,
	})
}

func (c *OrganizationController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req organization.OrganizationReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Update(r.Context(), userID, chi.URLParam(r, "id"), req)
	if err != nil {
		httpapi.WriteError(w, err, "update organization")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":       "organization updated",
		"organizations": item,
	})
}

func (c *OrganizationController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	if err := c.Service.Delete(r.Context(), userID, chi.URLParam(r, "id")); err != nil {
		httpapi.WriteError(w, err, "delete organization")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "organization deleted",
	})
}
