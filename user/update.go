package user

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// UpdateUser updates a user.
func (r *ResolverForUser) UpdateUser(ctx context.Context, id int, name string, pass *string, admin bool) (*gqlmodel.User, error) {
	user := new(model.User)
	find := r.DB.Find(user, id)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("user with id %d does not exist", id)
	}
	if find.Error != nil {
		return nil, find.Error
	}

	user.Name = name
	user.Admin = admin

	if pass != nil {
		user.Pass = createPassword(*pass, r.PassStrength)
	}

	update := r.DB.Save(user)
	if update.Error != nil {
		return nil, update.Error
	}
	return ToExternal(r.DB, user)
}
