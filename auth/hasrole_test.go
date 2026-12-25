package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func assertUnauthenticated(t *testing.T, err error) {
	t.Helper()
	var gqlErr *gqlerror.Error
	assert.True(t, errors.As(err, &gqlErr))
	if gqlErr != nil {
		assert.Equal(t, "you need to login", gqlErr.Message)
		assert.Equal(t, "UNAUTHENTICATED", gqlErr.Extensions["code"])
	}
}

var (
	successResp = struct{}{}
)

func TestHasRole_requiredUser_givenAdmin_succeeds(t *testing.T) {
	res, err := auth.HasRole()(fake.UserWithPerm(1, true), nil, noop, gqlmodel.RoleUser)
	assert.Nil(t, err)
	assert.Equal(t, successResp, res)
}

func TestHasRole_requiredAdmin_givenAdmin_succeeds(t *testing.T) {
	res, err := auth.HasRole()(fake.UserWithPerm(1, true), nil, noop, gqlmodel.RoleAdmin)
	assert.Nil(t, err)
	assert.Equal(t, successResp, res)
}

func TestHasRole_requiredUser_givenUser_succeeds(t *testing.T) {
	res, err := auth.HasRole()(fake.UserWithPerm(1, false), nil, noop, gqlmodel.RoleUser)
	assert.Nil(t, err)
	assert.Equal(t, successResp, res)
}

func TestHasRole_requiredAdmin_givenUser_fails(t *testing.T) {
	res, err := auth.HasRole()(fake.UserWithPerm(1, false), nil, noop, gqlmodel.RoleAdmin)
	assert.Nil(t, res)
	assert.EqualError(t, err, "permission denied")
}

func TestHasRole_requiredAdmin_noUserGiven_fails(t *testing.T) {
	res, err := auth.HasRole()(context.Background(), nil, noop, gqlmodel.RoleAdmin)
	assert.Nil(t, res)
	assertUnauthenticated(t, err)
}

func TestHasRole_requiredUser_noUserGiven_fails(t *testing.T) {
	res, err := auth.HasRole()(context.Background(), nil, noop, gqlmodel.RoleUser)
	assert.Nil(t, res)
	assertUnauthenticated(t, err)
}

func noop(context.Context) (res interface{}, err error) {
	return successResp, nil
}
