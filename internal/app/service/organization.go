package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/organization"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrganizationService struct {
	DB *gorm.DB
}

func (s *OrganizationService) List(ctx context.Context, userID string) ([]database.Organization, error) {
	var items []database.Organization
	err := s.DB.WithContext(ctx).
		Where("id IN (?)", organizationIDsForUser(ctx, s.DB, userID)).
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []database.Organization{}
	}
	return items, nil
}

func (s *OrganizationService) Get(ctx context.Context, userID, id string) (*database.Organization, error) {
	return s.loadForMember(ctx, userID, id)
}

func (s *OrganizationService) Create(ctx context.Context, userID string, req organization.OrganizationReq) (*database.Organization, error) {
	name, slug, err := validateOrganizationRequest(req)
	if err != nil {
		return nil, err
	}

	var existing int64
	if err := s.DB.WithContext(ctx).
		Model(&database.Organization{}).
		Where("slug = ?", slug).
		Count(&existing).Error; err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, Conflict("slug already in use")
	}

	item := database.Organization{
		ID:       uuid.NewString(),
		Name:     name,
		Slug:     slug,
		Logo:     optionalString(req.Logo),
		Metadata: optionalString(req.Metadata),
	}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(&item).Error; err != nil {
			return err
		}
		return tx.Omit(clause.Associations).Create(&database.Member{
			ID:             uuid.NewString(),
			OrganizationID: item.ID,
			UserID:         userID,
			Role:           RoleOwner,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *OrganizationService) Update(ctx context.Context, userID, id string, req organization.OrganizationReq) (*database.Organization, error) {
	item, err := s.loadForOwner(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	name, slug, err := validateOrganizationRequest(req)
	if err != nil {
		return nil, err
	}

	var existing int64
	if err := s.DB.WithContext(ctx).
		Model(&database.Organization{}).
		Where("slug = ? AND id <> ?", slug, item.ID).
		Count(&existing).Error; err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, Conflict("slug already in use")
	}

	item.Name = name
	item.Slug = slug
	item.Logo = optionalString(req.Logo)
	item.Metadata = optionalString(req.Metadata)
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *OrganizationService) Delete(ctx context.Context, userID, id string) error {
	item, err := s.loadForOwner(ctx, userID, id)
	if err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Omit(clause.Associations).Delete(item).Error
}

func (s *OrganizationService) loadForMember(ctx context.Context, userID, id string) (*database.Organization, error) {
	var item database.Organization
	err := s.DB.WithContext(ctx).
		Where("id = ? AND id IN (?)", id, organizationIDsForUser(ctx, s.DB, userID)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *OrganizationService) loadForOwner(ctx context.Context, userID, id string) (*database.Organization, error) {
	var item database.Organization
	err := s.DB.WithContext(ctx).
		Where("id = ? AND id IN (?)", id, organizationIDsForUser(ctx, s.DB, userID, RoleOwner)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func validateOrganizationRequest(req organization.OrganizationReq) (string, string, error) {
	name, err := requiredString(req.Name, "name")
	if err != nil {
		return "", "", err
	}
	slug, err := requiredString(req.Slug, "slug")
	if err != nil {
		return "", "", err
	}
	return name, slug, nil
}
