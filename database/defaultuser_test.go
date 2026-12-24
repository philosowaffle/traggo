package database

import (
	"testing"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/user/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureDefaultUser_CreatesOnlyOnce(t *testing.T) {
	db, err := New("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()

	created, err := EnsureDefaultUser(db, "admin", "secret", 4)
	require.NoError(t, err)
	assert.True(t, created)

	created, err = EnsureDefaultUser(db, "admin", "other", 4)
	require.NoError(t, err)
	assert.False(t, created)

	var users []model.User
	require.NoError(t, db.Find(&users).Error)
	require.Len(t, users, 1)
	assert.Equal(t, "admin", users[0].Name)
	assert.True(t, users[0].Admin)
	assert.True(t, password.ComparePassword(users[0].Pass, []byte("secret")))
}
