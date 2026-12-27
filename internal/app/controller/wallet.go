package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/dto/wallet"
	"backend-go/internal/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type WalletController struct {
	Service *service.WalletService
}

func (c *WalletController) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req wallet.WalletReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Create(r.Context(), userID, req)
	if err != nil {
		httpapi.WriteError(w, err, "create wallet")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message": "wallet created",
		"wallets": item,
	})
}

func (c *WalletController) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.RequestUserID(w, r)
	if !ok {
		return
	}

	var req wallet.WalletReq
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	item, err := c.Service.Update(r.Context(), userID, chi.URLParam(r, "id"), req)
	if err != nil {
		httpapi.WriteError(w, err, "update wallet")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "wallet updated",
		"wallets": item,
	})
}
