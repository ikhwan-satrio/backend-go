package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/dto/financialgoal"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type FinancialGoalController struct {
	Service *service.FinancialGoalService
}

func (c *FinancialGoalController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req financialgoal.FinancialGoalReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Create(r.Context(), userID, req)
	if err != nil {
		httpapi.WriteError(w, err, "create financial goal")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message":         "financial goal created",
		"financial_goals": item,
	})
}

func (c *FinancialGoalController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req financialgoal.FinancialGoalReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Update(r.Context(), userID, chi.URLParam(r, "id"), req)
	if err != nil {
		httpapi.WriteError(w, err, "update financial goal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":         "financial goal updated",
		"financial_goals": item,
	})
}
