package user

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// CurrentUser returns the current user.
func (r *ResolverForUser) CurrentUser(ctx context.Context) (*gqlmodel.User, error) {
	user := auth.GetUser(ctx)
	if user == nil {
		return nil, nil
	}
	result := toExternal(user)
	result.LastProfileID = nil
	if user.LastProfileID != 0 {
		var count int
		if err := r.DB.Model(new(model.Profile)).
			Where("id = ? AND user_id = ?", user.LastProfileID, user.ID).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			id := user.LastProfileID
			result.LastProfileID = &id
		}
	}
	return result, nil
}
