package user

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// RemoveUser removes a user
func (r *ResolverForUser) RemoveUser(ctx context.Context, id int) (*gqlmodel.User, error) {
	user := model.User{ID: id}
	find := r.DB.Find(&user)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("user with id %d does not exist", user.ID)
	}
	if find.Error != nil {
		return nil, find.Error
	}

	remove := r.DB.Delete(&user)
	if remove.Error != nil {
		return nil, remove.Error
	}
	return ToExternal(r.DB, &user)
}
