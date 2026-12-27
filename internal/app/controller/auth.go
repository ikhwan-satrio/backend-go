package controller

import (
	"backend-go/internal/app/httpapi"
	"backend-go/internal/app/service"
	"backend-go/internal/config"
	"backend-go/internal/dto/login"
	"backend-go/internal/dto/users"
	"backend-go/internal/httpx"
	"backend-go/internal/middleware"
	"net/http"
)

type AuthController struct {
	AppConfig config.AppConfig
	Service   *service.AuthService
}

func (c *AuthController) RegisterPost(w http.ResponseWriter, r *http.Request) {
	var req users.CreateUserRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	if err := c.Service.Register(r.Context(), req); err != nil {
		httpapi.WriteError(w, err, "create user")
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message": "user created successfully!",
	})
}

func (c *AuthController) LoginPost(w http.ResponseWriter, r *http.Request) {
	var req login.LoginRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	user, err := c.Service.Login(r.Context(), req)
	if err != nil {
		httpapi.WriteError(w, err, "process login")
		return
	}

	sess, err := c.Service.CreateSession(r.Context(), w, user.ID)
	if err != nil {
		httpapi.WriteError(w, err, "create session")
		return
	}

	httpx.JSON(w, http.StatusOK, &login.LoginResponse{
		Message:   "login successful",
		ExpiresAt: sess.ExpiresAt,
		User: login.User{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
	})
}

func (c *AuthController) LogoutPost(w http.ResponseWriter, r *http.Request) {
	if err := c.logout(w, r); err != nil {
		httpapi.WriteError(w, err, "logout")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]string{"message": "logout successful"})
}

func (c *AuthController) LogoutGet(w http.ResponseWriter, r *http.Request) {
	if err := c.logout(w, r); err != nil {
		http.Error(w, "failed to logout", http.StatusInternalServerError)
		return
	}

	if c.AppConfig.FrontendURL != "" {
		http.Redirect(w, r, c.AppConfig.FrontendURL, http.StatusSeeOther)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]string{"message": "logout successful"})
}

func (c *AuthController) logout(w http.ResponseWriter, r *http.Request) error {
	var rawToken string
	if cookie, err := r.Cookie(c.AppConfig.SessionCookieName); err == nil {
		rawToken = cookie.Value
	}
	return c.Service.Logout(r.Context(), w, rawToken)
}

func (c *AuthController) MeGet(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := c.Service.Me(r.Context(), userID)
	if err != nil {
		httpapi.WriteError(w, err, "get user")
		return
	}

	httpx.JSON(w, http.StatusOK, &login.User{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	})
}
