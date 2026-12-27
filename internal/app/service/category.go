package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/category"
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CategoryService struct {
	DB *gorm.DB
}

func (s *CategoryService) Create(ctx context.Context, userID string, req category.CategoryReq) (*database.Category, error) {
	name, err := requiredString(req.Name, "name")
	if err != nil {
		return nil, err
	}
	categoryType, err := requiredString(req.Type, "type")
	if err != nil {
		return nil, err
	}
	organizationID, err := validateOrganizationAccess(ctx, s.DB, userID, req.OrganizationID)
	if err != nil {
		return nil, err
	}

	item := &database.Category{
		Name:           name,
		Icon:           optionalString(req.Icon),
		Type:           categoryType,
		OrganizationID: organizationID,
		UserID:         userID,
	}
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *CategoryService) Update(ctx context.Context, userID, id string, req category.CategoryReq) (*database.Category, error) {
	item, err := loadOwned[database.Category](ctx, s.DB, userID, id)
	if err != nil {
		return nil, err
	}

	name, err := requiredString(req.Name, "name")
	if err != nil {
		return nil, err
	}
	categoryType, err := requiredString(req.Type, "type")
	if err != nil {
		return nil, err
	}
	organizationID, err := validateOrganizationAccess(ctx, s.DB, userID, req.OrganizationID)
	if err != nil {
		return nil, err
	}

	item.Name = name
	item.Icon = optionalString(req.Icon)
	item.Type = categoryType
	item.OrganizationID = organizationID
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}
