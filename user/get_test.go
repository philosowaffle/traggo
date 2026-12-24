package user

import (
	"context"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/require"
)

func TestGQL_Users(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	resolver := ResolverForUser{DB: db.DB, PassStrength: 4}
	db.NewUserPass(1, "jmattheis", unicornPW, true)
	db.NewUserPass(2, "broderpeters", ponyPW, false)

	users, err := resolver.Users(context.Background())

	require.Nil(t, err)
	expected := []*gqlmodel.User{
		{
			Name:  "jmattheis",
			ID:    1,
			Admin: true,
		},
		{
			Name:  "broderpeters",
			ID:    2,
			Admin: false,
		},
	}
	require.Equal(t, expected, users)
}
