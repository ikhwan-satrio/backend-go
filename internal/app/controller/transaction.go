package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/dto/transaction"
	"backend-go/internal/httpx"
	"net/http"
)

type TransactionController struct {
	Service *service.TransactionService
}

func (c *TransactionController) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	transactions, err := c.Service.List(r.Context(), userID)
	if err != nil {
		httpapi.WriteError(w, err, "load transactions")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":      "transactions loaded",
		"transactions": transactions,
	})
}

func (c *TransactionController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req transaction.TransactionReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	created, err := c.Service.Create(r.Context(), userID, req)
	if err != nil {
		httpapi.WriteError(w, err, "create transaction")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message":      "transaction created",
		"transactions": created,
	})
}
