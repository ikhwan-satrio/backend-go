package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/dto/recurringtransaction"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type RecurringTransactionController struct {
	Service *service.RecurringTransactionService
}

func (c *RecurringTransactionController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req recurringtransaction.RecurringTransactionReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Create(r.Context(), userID, req)
	if err != nil {
		httpapi.WriteError(w, err, "create recurring transaction")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message":                "recurring transaction created",
		"recurring_transactions": item,
	})
}

func (c *RecurringTransactionController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req recurringtransaction.RecurringTransactionReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Update(r.Context(), userID, chi.URLParam(r, "id"), req)
	if err != nil {
		httpapi.WriteError(w, err, "update recurring transaction")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":                "recurring transaction updated",
		"recurring_transactions": item,
	})
}
