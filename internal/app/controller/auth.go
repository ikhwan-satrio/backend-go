package controller

import (
	"backend-go/internal/app/database"
	"backend-go/internal/app/redis"
	"backend-go/internal/auth"
	"backend-go/internal/config"
	"backend-go/internal/dto/login"
	"backend-go/internal/dto/users"
	"backend-go/internal/httpx"
	"backend-go/internal/logging"
	"backend-go/internal/middleware"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const credentialProviderID = "credential"

type AuthController struct {
	AppConfig config.AppConfig
	DB        *gorm.DB
	Sessions  *auth.SessionService
}

func (c *AuthController) RegisterPost(w http.ResponseWriter, r *http.Request) {
	var req users.CreateUserRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if req.Name == "" || email == "" || req.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "name, email and password are required")
		return
	}

	ctx := r.Context()

	_, err := gorm.G[database.User](c.DB).Where("email = ?", email).First(ctx)
	if err == nil {
		httpx.Error(w, http.StatusConflict, fmt.Sprintf("email %s is already registered", email))
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		logging.Auth.Errorf("query user by email error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to check email")
		return
	}

	hashedPw, err := bcrypt.GenerateFromPassword([]byte(req.Password), c.AppConfig.PasswordCost)
	if err != nil {
		logging.Auth.Errorf("hash password error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	newUsr := &database.User{
		ID:    uuid.NewString(),
		Name:  req.Name,
		Email: email,
	}

	err = c.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(newUsr).Error; err != nil {
			return err
		}
		pw := string(hashedPw)
		return tx.Create(&database.Account{
			ID:         uuid.NewString(),
			UserID:     newUsr.ID,
			AccountID:  newUsr.ID,
			ProviderID: credentialProviderID,
			Password:   &pw,
		}).Error
	})
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, fmt.Sprintf("error: %s", err.Error()))
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message": "user created successfully!",
	})
}

func (c *AuthController) LoginPost(w http.ResponseWriter, r *http.Request) {
	var req login.LoginRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" || req.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "email and password are required")
		return
	}

	ctx := r.Context()

	var user database.User
	if err := c.DB.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.Error(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		logging.Auth.Errorf("login query user error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to process login")
		return
	}

	var account database.Account
	if err := c.DB.WithContext(ctx).
		Where("user_id = ? AND provider_id = ?", user.ID, credentialProviderID).
		First(&account).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.Error(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		logging.Auth.Errorf("login query account error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to process login")
		return
	}
	if account.Password == nil || bcrypt.CompareHashAndPassword([]byte(*account.Password), []byte(req.Password)) != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	sess, err := c.Sessions.CreateSession(ctx, w, user.ID)
	if err != nil {
		logging.Auth.Errorf("create session error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to create session")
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
		logging.Auth.Errorf("logout error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to logout")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]string{"message": "logout successful"})
}

func (c *AuthController) LogoutGet(w http.ResponseWriter, r *http.Request) {
	if err := c.logout(w, r); err != nil {
		logging.Auth.Errorf("logout error: %v", err)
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
	return c.Sessions.DeleteSession(r.Context(), w, rawToken)
}

func (c *AuthController) MeGet(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	loadUser := func() (database.User, error) {
		var u database.User
		if err := c.DB.WithContext(ctx).Where("id = ?", userID).First(&u).Error; err != nil {
			return database.User{}, err
		}
		return u, nil
	}

	var user database.User
	var err error
	if c.AppConfig.RedisEnabled {
		rdb := redis.NewRedisClient()
		cacheKey := fmt.Sprintf("users:%v:me", userID)
		user, err = redis.WithCache(ctx, rdb, cacheKey, 2*time.Minute, loadUser)
	} else {
		user, err = loadUser()
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.Error(w, http.StatusNotFound, "user not found")
			return
		}
		logging.Auth.Errorf("get user error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	httpx.JSON(w, http.StatusOK, &login.User{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	})
}
