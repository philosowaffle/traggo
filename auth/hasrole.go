package auth

import (
	"context"
	"errors"

	"github.com/99designs/gqlgen/graphql"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func errUnauthenticated() error {
	return &gqlerror.Error{
		Message:    "you need to login",
		Extensions: map[string]interface{}{"code": "UNAUTHENTICATED"},
	}
}

// HasRole checks if the current user has sufficient permissions.
func HasRole() func(ctx context.Context, obj interface{}, next graphql.Resolver, role gqlmodel.Role) (res interface{}, err error) {
	return func(ctx context.Context, obj interface{}, next graphql.Resolver, role gqlmodel.Role) (interface{}, error) {
		user := GetUser(ctx)

		if user == nil {
			return nil, errUnauthenticated()
		}

		if role == gqlmodel.RoleAdmin && !user.Admin {
			return nil, errors.New("permission denied")
		}

		return next(ctx)
	}
}
