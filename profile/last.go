package profile

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// SetLastProfile remembers the profile a user last selected.
func (r *ResolverForProfile) SetLastProfile(ctx context.Context, id int) (*gqlmodel.Profile, error) {
	user := auth.GetUser(ctx)
	p := model.Profile{}
	find := r.DB.Where("id = ? AND user_id = ?", id, user.ID).Find(&p)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("profile with id %d does not exist", id)
	}
	if find.Error != nil {
		return nil, find.Error
	}
	if err := r.DB.Model(new(model.User)).Where("id = ?", user.ID).Update("last_profile_id", id).Error; err != nil {
		return nil, err
	}
	count, err := timeSpanCount(r.DB, id)
	if err != nil {
		return nil, err
	}
	return toExternal(p, count), nil
}
