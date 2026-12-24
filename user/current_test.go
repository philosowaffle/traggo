package user

import (
	"context"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func TestGQL_CurrentUser_withUser(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	resolver := ResolverForUser{DB: db.DB}
	result, err := resolver.CurrentUser(fake.UserWithPerm(2, true))

	require.Nil(t, err)
	expected := &gqlmodel.User{
		ID:    2,
		Name:  "fake",
		Admin: true,
	}

	require.Equal(t, expected, result)
}

func TestGQL_CurrentUser_noUser(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	resolver := ResolverForUser{DB: db.DB}
	result, err := resolver.CurrentUser(context.Background())

	require.Nil(t, err)
	require.Nil(t, result)
}
