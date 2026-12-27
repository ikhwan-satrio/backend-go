package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/dto/budget"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type BudgetController struct {
	Service *service.BudgetService
}

func (c *BudgetController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req budget.BudgetReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Create(r.Context(), userID, req)
	if err != nil {
		httpapi.WriteError(w, err, "create budget")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message": "budget created",
		"budgets": item,
	})
}

func (c *BudgetController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req budget.BudgetReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Update(r.Context(), userID, chi.URLParam(r, "id"), req)
	if err != nil {
		httpapi.WriteError(w, err, "update budget")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "budget updated",
		"budgets": item,
	})
}
