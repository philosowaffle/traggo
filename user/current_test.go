package user

import (
	"context"
	"testing"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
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

func TestGQL_CurrentUser_lastProfileId(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u := db.User(1)
	work := u.InProfile("Work")
	resolver := ResolverForUser{DB: db.DB}

	valid := auth.WithUser(context.Background(), &model.User{ID: 1, Name: "fake", Admin: true, LastProfileID: work.Profile.ID})
	result, err := resolver.CurrentUser(valid)
	require.NoError(t, err)
	require.NotNil(t, result.LastProfileID)
	require.Equal(t, work.Profile.ID, *result.LastProfileID)

	invalid := auth.WithUser(context.Background(), &model.User{ID: 1, Name: "fake", Admin: true, LastProfileID: 9999})
	result, err = resolver.CurrentUser(invalid)
	require.NoError(t, err)
	require.Nil(t, result.LastProfileID)
}
