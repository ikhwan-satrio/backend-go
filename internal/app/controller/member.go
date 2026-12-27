package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/dto/member"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type MemberController struct {
	Service *service.MemberService
}

func (c *MemberController) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	items, err := c.Service.List(r.Context(), userID)
	if err != nil {
		httpapi.WriteError(w, err, "load members")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "members loaded",
		"members": items,
	})
}

func (c *MemberController) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	item, err := c.Service.Get(r.Context(), userID, chi.URLParam(r, "id"))
	if err != nil {
		httpapi.WriteError(w, err, "load member")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "member loaded",
		"members": item,
	})
}

func (c *MemberController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req member.MemberReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Create(r.Context(), userID, req)
	if err != nil {
		httpapi.WriteError(w, err, "create member")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message": "member created",
		"members": item,
	})
}

func (c *MemberController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req member.MemberReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Update(r.Context(), userID, chi.URLParam(r, "id"), req)
	if err != nil {
		httpapi.WriteError(w, err, "update member")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "member updated",
		"members": item,
	})
}

func (c *MemberController) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	if err := c.Service.Delete(r.Context(), userID, chi.URLParam(r, "id")); err != nil {
		httpapi.WriteError(w, err, "delete member")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "member deleted",
	})
}
