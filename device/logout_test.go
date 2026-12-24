package device

import (
	"context"
	"testing"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/require"
)

func TestGQL_Logout_authenticated_removesDeviceAndCallsDestroy(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	device := db.User(1).NewDevice(2, "abc", "Browser")
	resolver := ResolverForDevice{DB: db.DB}

	destroyed := false
	ctx := auth.WithDestroySession(auth.WithDevice(context.Background(), &device), func() {
		destroyed = true
	})

	result, err := resolver.Logout(ctx)

	require.Nil(t, err)
	require.True(t, result)
	require.True(t, destroyed)
	assertDeviceCount(t, db, 0)
}

func TestGQL_Logout_unauthenticated_stillCallsDestroy(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	resolver := ResolverForDevice{DB: db.DB}

	destroyed := false
	ctx := auth.WithDestroySession(context.Background(), func() {
		destroyed = true
	})

	result, err := resolver.Logout(ctx)

	require.Nil(t, err)
	require.True(t, result)
	require.True(t, destroyed)
}

func TestGQL_Logout_authenticated_removesOnlyCurrentDevice(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	current := user.NewDevice(2, "current", "Browser")
	user.NewDevice(3, "other", "Android")
	resolver := ResolverForDevice{DB: db.DB}

	ctx := auth.WithDestroySession(auth.WithDevice(context.Background(), &current), func() {})
	result, err := resolver.Logout(ctx)

	require.Nil(t, err)
	require.True(t, result)
	assertDeviceCount(t, db, 1)
	var remaining model.Device
	require.Nil(t, db.Find(&remaining, 3).Error)
	require.Equal(t, 3, remaining.ID)
}
