package profile

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// CreateProfile creates a profile for the signed-in user.
func (r *ResolverForProfile) CreateProfile(ctx context.Context, name string) (*gqlmodel.Profile, error) {
	userID := auth.GetUser(ctx).ID
	validName, err := ValidateName(r.DB, userID, 0, name)
	if err != nil {
		return nil, err
	}
	p := model.Profile{UserID: userID, Name: validName}
	if err := r.DB.Create(&p).Error; err != nil {
		return nil, err
	}
	return toExternal(p, 0), nil
}
