package service

import (
	"backend-go/internal/app/database"
	"backend-go/internal/dto/member"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MemberService struct {
	DB *gorm.DB
}

func (s *MemberService) List(ctx context.Context, userID string) ([]database.Member, error) {
	var items []database.Member
	err := s.DB.WithContext(ctx).
		Where("organization_id IN (?)", organizationIDsForUser(ctx, s.DB, userID)).
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []database.Member{}
	}
	return items, nil
}

func (s *MemberService) Get(ctx context.Context, userID, id string) (*database.Member, error) {
	var item database.Member
	err := s.DB.WithContext(ctx).
		Where("id = ? AND organization_id IN (?)", id, organizationIDsForUser(ctx, s.DB, userID)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *MemberService) Create(ctx context.Context, userID string, req member.MemberReq) (*database.Member, error) {
	organizationID, err := requiredString(req.OrganizationID, "organization_id")
	if err != nil {
		return nil, err
	}
	targetUserID, err := requiredString(req.UserID, "user_id")
	if err != nil {
		return nil, err
	}
	role, err := validateRole(req.Role, RoleMember)
	if err != nil {
		return nil, err
	}

	owner, err := isOrganizationOwner(ctx, s.DB, userID, organizationID)
	if err != nil {
		return nil, err
	}
	if !owner {
		return nil, Forbidden("only organization owner can manage members")
	}

	var userCount int64
	if err := s.DB.WithContext(ctx).
		Model(&database.User{}).
		Where("id = ?", targetUserID).
		Count(&userCount).Error; err != nil {
		return nil, err
	}
	if userCount == 0 {
		return nil, Invalid("user_id not found")
	}

	var duplicate int64
	if err := s.DB.WithContext(ctx).
		Model(&database.Member{}).
		Where("organization_id = ? AND user_id = ?", organizationID, targetUserID).
		Count(&duplicate).Error; err != nil {
		return nil, err
	}
	if duplicate > 0 {
		return nil, Conflict("user is already a member of this organization")
	}

	item := &database.Member{
		ID:             uuid.NewString(),
		OrganizationID: organizationID,
		UserID:         targetUserID,
		Role:           role,
	}
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *MemberService) Update(ctx context.Context, userID, id string, req member.MemberReq) (*database.Member, error) {
	item, err := s.loadForOwner(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if req.OrganizationID != "" && req.OrganizationID != item.OrganizationID {
		return nil, Invalid("organization_id cannot be changed")
	}
	if req.UserID != "" && req.UserID != item.UserID {
		return nil, Invalid("user_id cannot be changed")
	}
	role, err := validateRole(req.Role, "")
	if err != nil {
		return nil, err
	}

	if item.Role == RoleOwner && role != RoleOwner {
		var otherOwners int64
		if err := s.DB.WithContext(ctx).
			Model(&database.Member{}).
			Where("organization_id = ? AND role = ? AND id <> ?", item.OrganizationID, RoleOwner, item.ID).
			Count(&otherOwners).Error; err != nil {
			return nil, err
		}
		if otherOwners == 0 {
			return nil, Invalid("organization must have at least one owner")
		}
	}

	item.Role = role
	if err := s.DB.WithContext(ctx).Omit(clause.Associations).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *MemberService) Delete(ctx context.Context, userID, id string) error {
	item, err := s.loadForOwner(ctx, userID, id)
	if err != nil {
		return err
	}

	if item.Role == RoleOwner {
		var otherOwners int64
		if err := s.DB.WithContext(ctx).
			Model(&database.Member{}).
			Where("organization_id = ? AND role = ? AND id <> ?", item.OrganizationID, RoleOwner, item.ID).
			Count(&otherOwners).Error; err != nil {
			return err
		}
		if otherOwners == 0 {
			return Invalid("organization must have at least one owner")
		}
	}

	return s.DB.WithContext(ctx).Omit(clause.Associations).Delete(item).Error
}

func (s *MemberService) loadForOwner(ctx context.Context, userID, id string) (*database.Member, error) {
	var item database.Member
	err := s.DB.WithContext(ctx).
		Where("id = ? AND organization_id IN (?)", id, organizationIDsForUser(ctx, s.DB, userID, RoleOwner)).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}
