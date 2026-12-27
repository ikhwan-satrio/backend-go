package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/dto/invitation"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type InvitationController struct {
	Service *service.InvitationService
}

func (c *InvitationController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	items, err := c.Service.List(r.Context(), userID)
	if err != nil {
		httpapi.WriteError(w, err, "load invitations")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":     "invitations loaded",
		"invitations": items,
	})
}

func (c *InvitationController) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.Service.Get(r.Context(), userID, chi.URLParam(r, "id"))
	if err != nil {
		httpapi.WriteError(w, err, "load invitation")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":     "invitation loaded",
		"invitations": item,
	})
}

func (c *InvitationController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req invitation.InvitationReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Create(r.Context(), userID, req)
	if err != nil {
		httpapi.WriteError(w, err, "create invitation")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message":     "invitation created",
		"invitations": item,
	})
}

func (c *InvitationController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req invitation.InvitationReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Update(r.Context(), userID, chi.URLParam(r, "id"), req)
	if err != nil {
		httpapi.WriteError(w, err, "update invitation")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":     "invitation updated",
		"invitations": item,
	})
}

func (c *InvitationController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	if err := c.Service.Delete(r.Context(), userID, chi.URLParam(r, "id")); err != nil {
		httpapi.WriteError(w, err, "delete invitation")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "invitation deleted",
	})
}
