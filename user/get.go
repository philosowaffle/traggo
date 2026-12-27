package user

import (
	"context"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// Users returns all users.
func (r *ResolverForUser) Users(ctx context.Context) ([]*gqlmodel.User, error) {
	var users []model.User
	find := r.DB.Find(&users)
	result := make([]*gqlmodel.User, 0, len(users))
	for i := range users {
		result = append(result, toExternal(&users[i]))
	}
	return result, find.Error
}
