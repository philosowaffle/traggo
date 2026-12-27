package fake

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/model"
)

// User create a context with a fake user.
func User(id int) context.Context {
	return UserWithPerm(id, true)
}

// UserWithPerm create a context with a fake user.
func UserWithPerm(id int, admin bool) context.Context {
	return auth.WithUser(context.Background(), &model.User{
		ID:    id,
		Name:  "fake",
		Admin: admin,
	})
}

// UserInProfile create a context with a fake user and X-Traggo-Profile header.
func UserInProfile(id int, header string) context.Context {
	return auth.WithProfileHeader(UserWithPerm(id, true), header)
}
