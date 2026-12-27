package profile

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// UpdateProfile renames a profile owned by the signed-in user.
func (r *ResolverForProfile) UpdateProfile(ctx context.Context, id int, name string) (*gqlmodel.Profile, error) {
	userID := auth.GetUser(ctx).ID
	p := model.Profile{}
	find := r.DB.Where("id = ? AND user_id = ?", id, userID).Find(&p)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("profile with id %d does not exist", id)
	}
	if find.Error != nil {
		return nil, find.Error
	}
	validName, err := ValidateName(r.DB, userID, id, name)
	if err != nil {
		return nil, err
	}
	p.Name = validName
	if err := r.DB.Save(&p).Error; err != nil {
		return nil, err
	}
	count, err := timeSpanCount(r.DB, p.ID)
	if err != nil {
		return nil, err
	}
	return toExternal(p, count), nil
}
