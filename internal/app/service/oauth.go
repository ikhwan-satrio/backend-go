package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/auth/providers"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OAuthService struct {
	DB *gorm.DB
}

func (s *OAuthService) UpsertUserAndAccount(ctx context.Context, prof *providers.Profile) (*database.User, error) {
	var user database.User

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var account database.Account
		err := tx.Where("provider_id = ? AND account_id = ?", prof.Provider, prof.ProviderAccountID).First(&account).Error
		switch {
		case err == nil:
			if prof.AccessToken != "" {
				account.AccessToken = &prof.AccessToken
			}
			if prof.RefreshToken != "" {
				account.RefreshToken = &prof.RefreshToken
			}
			if prof.ExpiresAt != nil {
				account.AccessTokenExpiresAt = prof.ExpiresAt
			}
			if err := tx.Save(&account).Error; err != nil {
				return err
			}
			return tx.Where("id = ?", account.UserID).First(&user).Error
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}

		if prof.Email == "" {
			return errors.New("email is not available from provider")
		}

		var existing database.User
		err = tx.Where("email = ?", prof.Email).First(&existing).Error
		switch {
		case err == nil:
			user = existing
			if (user.Image == nil || *user.Image == "") && prof.AvatarURL != "" {
				image := prof.AvatarURL
				user.Image = &image
				if err := tx.Save(&user).Error; err != nil {
					return err
				}
			}
		case errors.Is(err, gorm.ErrRecordNotFound):
			user = database.User{
				ID:    uuid.NewString(),
				Name:  prof.Name,
				Email: prof.Email,
			}
			if prof.AvatarURL != "" {
				image := prof.AvatarURL
				user.Image = &image
			}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
		default:
			return err
		}

		account = database.Account{
			ID:                   uuid.NewString(),
			UserID:               user.ID,
			ProviderID:           prof.Provider,
			AccountID:            prof.ProviderAccountID,
			AccessTokenExpiresAt: prof.ExpiresAt,
		}
		if prof.AccessToken != "" {
			account.AccessToken = &prof.AccessToken
		}
		if prof.RefreshToken != "" {
			account.RefreshToken = &prof.RefreshToken
		}
		return tx.Create(&account).Error
	})
	if err != nil {
		return nil, err
	}

	return &user, nil
}
