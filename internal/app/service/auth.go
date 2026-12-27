package service

import (
	"backend-go/internal/app/database"
	appredis "backend-go/internal/app/redis"
	"backend-go/internal/auth"
	"backend-go/internal/config"
	"backend-go/internal/dto/login"
	"backend-go/internal/dto/users"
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

type AuthService struct {
	AppConfig config.AppConfig
	DB        *gorm.DB
	Sessions  *auth.SessionService
}

func (s *AuthService) Register(ctx context.Context, req users.CreateUserRequest) error {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if req.Name == "" || email == "" || req.Password == "" {
		return Invalid("name, email and password are required")
	}

	_, err := gorm.G[database.User](s.DB).Where("email = ?", email).First(ctx)
	if err == nil {
		return Conflict(fmt.Sprintf("email %s is already registered", email))
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return Internal("failed to check email", err)
	}

	hashedPw, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.AppConfig.PasswordCost)
	if err != nil {
		return Internal("failed to create user", err)
	}

	newUsr := &database.User{
		ID:    uuid.NewString(),
		Name:  req.Name,
		Email: email,
	}

	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
		return Invalid(fmt.Sprintf("error: %s", err.Error()))
	}
	return nil
}

func (s *AuthService) Login(ctx context.Context, req login.LoginRequest) (*database.User, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" || req.Password == "" {
		return nil, Invalid("email and password are required")
	}

	var user database.User
	if err := s.DB.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, Unauthorized("invalid email or password")
		}
		return nil, Internal("failed to process login", err)
	}

	var account database.Account
	if err := s.DB.WithContext(ctx).
		Where("user_id = ? AND provider_id = ?", user.ID, credentialProviderID).
		First(&account).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, Unauthorized("invalid email or password")
		}
		return nil, Internal("failed to process login", err)
	}
	if account.Password == nil || bcrypt.CompareHashAndPassword([]byte(*account.Password), []byte(req.Password)) != nil {
		return nil, Unauthorized("invalid email or password")
	}
	return &user, nil
}

func (s *AuthService) CreateSession(ctx context.Context, w http.ResponseWriter, userID string) (*database.Session, error) {
	sess, err := s.Sessions.CreateSession(ctx, w, userID)
	if err != nil {
		return nil, Internal("failed to create session", err)
	}
	return sess, nil
}

func (s *AuthService) Logout(ctx context.Context, w http.ResponseWriter, rawToken string) error {
	if err := s.Sessions.DeleteSession(ctx, w, rawToken); err != nil {
		return Internal("failed to logout", err)
	}
	return nil
}

func (s *AuthService) Me(ctx context.Context, userID string) (*database.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	loadUser := func() (database.User, error) {
		var u database.User
		if err := s.DB.WithContext(ctx).Where("id = ?", userID).First(&u).Error; err != nil {
			return database.User{}, err
		}
		return u, nil
	}

	var user database.User
	var err error
	if s.AppConfig.RedisEnabled {
		rdb := appredis.NewRedisClient()
		cacheKey := fmt.Sprintf("users:%v:me", userID)
		user, err = appredis.WithCache(ctx, rdb, cacheKey, 2*time.Minute, loadUser)
	} else {
		user, err = loadUser()
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFound("user not found")
		}
		return nil, Internal("failed to get user", err)
	}
	return &user, nil
}
