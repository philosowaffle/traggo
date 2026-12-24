package database

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/philosowaffle/traggo/logger"
	"github.com/philosowaffle/traggo/model"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	logger.Init(zerolog.WarnLevel)
	os.Exit(m.Run())
}

func TestInvalidDialect(t *testing.T) {
	_, err := New("asdf", "testdb.db")
	assert.NotNil(t, err)
}

func TestCreateSqliteFolder(t *testing.T) {
	// ensure path not exists
	os.RemoveAll("somepath")

	db, err := New("sqlite3", "somepath/testdb.db")
	assert.Nil(t, err)
	assert.DirExists(t, "somepath")
	db.Close()

	assert.Nil(t, os.RemoveAll("somepath"))
}

func TestWithAlreadyExistingSqliteFolder(t *testing.T) {
	// ensure path not exists
	os.RemoveAll("somepath")
	os.MkdirAll("somepath", 0777)

	db, err := New("sqlite3", "somepath/testdb.db")
	assert.Nil(t, err)
	assert.DirExists(t, "somepath")
	db.Close()

	assert.Nil(t, os.RemoveAll("somepath"))
}

func TestPanicsOnMkdirError(t *testing.T) {
	os.RemoveAll("somepath")
	mkdirAll = func(path string, perm os.FileMode) error {
		return errors.New("ERROR")
	}
	assert.Panics(t, func() {
		New("sqlite3", "somepath/test.db")
	})
}

func TestMigrateDeviceTokens(t *testing.T) {
	db, err := New("sqlite3", ":memory:")
	assert.Nil(t, err)
	defer db.Close()

	assert.Nil(t, db.Create(&model.User{ID: 1, Name: "admin"}).Error)
	assert.Nil(t, db.Create(&model.Device{
		ID:     1,
		Token:  strings.Repeat("a", 20),
		Name:   "legacy",
		UserID: 1,
		Type:   model.TypeNoExpiry,
	}).Error)
	assert.Nil(t, db.Create(&model.Device{
		ID:     2,
		Token:  strings.Repeat("b", 64),
		Name:   "current",
		UserID: 1,
		Type:   model.TypeNoExpiry,
	}).Error)

	migrateDeviceTokens(db)

	var devices []model.Device
	assert.Nil(t, db.Find(&devices).Error)
	assert.Len(t, devices, 1)
	assert.Equal(t, 2, devices[0].ID)

	migrateDeviceTokens(db)

	devices = nil
	assert.Nil(t, db.Find(&devices).Error)
	assert.Len(t, devices, 1)
	assert.Equal(t, 2, devices[0].ID)
}
