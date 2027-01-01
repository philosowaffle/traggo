package user

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// CreateUser creates a user.
func (r *ResolverForUser) CreateUser(ctx context.Context, name string, pass string, admin bool) (*gqlmodel.User, error) {
	newUser := &model.User{
		Name:  name,
		Pass:  createPassword(pass, r.PassStrength),
		Admin: admin,
	}

	find := r.DB.Where("name = ?", newUser.Name).Find(&model.User{})
	if find.Error == nil {
		return nil, fmt.Errorf("user with name '%s' does already exist", newUser.Name)
	}
	if !find.RecordNotFound() {
		return nil, find.Error
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if err := tx.Create(&newUser).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if _, err := database.EnsureDefaultProfile(tx, newUser.ID); err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return ToExternal(r.DB, newUser)
}
