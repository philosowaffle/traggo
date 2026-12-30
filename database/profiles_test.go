package database

import (
	"path/filepath"
	"testing"

	"github.com/philosowaffle/traggo/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigrateProfiles_BackfillsLegacyNullRowsOnce(t *testing.T) {
	db, err := New("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()
	// Simulate a database created before the one-shot marker existed.
	require.NoError(t, db.Exec("DELETE FROM schema_markers").Error)

	require.NoError(t, db.Create(&model.User{ID: 1, Name: "a"}).Error)
	require.NoError(t, db.Create(&model.User{ID: 2, Name: "b"}).Error)
	require.NoError(t, db.Exec("INSERT INTO time_spans (id, user_id, profile_id) VALUES (1, 1, NULL)").Error)
	require.NoError(t, db.Exec("INSERT INTO tag_definitions (key, user_id, profile_id) VALUES ('tag', 1, NULL)").Error)
	require.NoError(t, db.Exec("INSERT INTO dashboards (id, user_id, name, profile_id) VALUES (1, 1, 'dash', NULL)").Error)
	require.NoError(t, db.Exec("INSERT INTO quick_add_tag_sets (id, user_id, name, profile_id) VALUES (1, 1, 'set', NULL)").Error)
	require.NoError(t, db.Exec("INSERT INTO time_spans (id, user_id, profile_id) VALUES (2, 2, NULL)").Error)

	require.NoError(t, migrateProfiles(db))

	var profiles []model.Profile
	require.NoError(t, db.Order("id asc").Find(&profiles).Error)
	require.Len(t, profiles, 2)
	assert.Equal(t, 1, profiles[0].UserID)
	assert.Equal(t, "Default", profiles[0].Name)
	assert.Equal(t, 2, profiles[1].UserID)

	checkProfile := func(table string, id int, want int) {
		var got int
		require.NoError(t, db.Raw("SELECT profile_id FROM "+table+" WHERE id = ?", id).Row().Scan(&got))
		assert.Equal(t, want, got, table)
	}
	checkProfile("time_spans", 1, profiles[0].ID)
	var tagProfile int
	require.NoError(t, db.Raw("SELECT profile_id FROM tag_definitions WHERE key = ?", "tag").Row().Scan(&tagProfile))
	assert.Equal(t, profiles[0].ID, tagProfile)
	checkProfile("dashboards", 1, profiles[0].ID)
	checkProfile("quick_add_tag_sets", 1, profiles[0].ID)
	checkProfile("time_spans", 2, profiles[1].ID)

	// After the one-shot backfill, NULL tag/dashboard rows are global and survive.
	require.NoError(t, db.Create(&model.TagDefinition{Key: "global", UserID: 1, Color: "#fff", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.Dashboard{UserID: 1, Name: "global dash", GlobalScope: model.DashboardScopeAll}).Error)
	require.NoError(t, migrateProfiles(db))

	var tagProfileID *int
	require.NoError(t, db.Raw("SELECT profile_id FROM tag_definitions WHERE key = ?", "global").Row().Scan(&tagProfileID))
	assert.Nil(t, tagProfileID)
	var dashProfileID *int
	require.NoError(t, db.Raw("SELECT profile_id FROM dashboards WHERE name = ?", "global dash").Row().Scan(&dashProfileID))
	assert.Nil(t, dashProfileID)

	var again []model.Profile
	require.NoError(t, db.Order("id asc").Find(&again).Error)
	assert.Equal(t, profiles, again)
}

func TestMigrateProfiles_GlobalRowsSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "traggo.db")
	db, err := New("sqlite3", path)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.User{ID: 1, Name: "a"}).Error)
	_, err = EnsureDefaultProfile(db, 1)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.TagDefinition{Key: "global", UserID: 1, Color: "#fff", CreateGlobal: true}).Error)
	require.NoError(t, db.Create(&model.Dashboard{UserID: 1, Name: "global dash", GlobalScope: model.DashboardScopeAll}).Error)
	require.NoError(t, db.Close())

	reopened, err := New("sqlite3", path)
	require.NoError(t, err)
	defer reopened.Close()
	require.NoError(t, migrateProfiles(reopened))

	var tagProfileID *int
	require.NoError(t, reopened.Raw("SELECT profile_id FROM tag_definitions WHERE key = ?", "global").Row().Scan(&tagProfileID))
	assert.Nil(t, tagProfileID)
	var dashProfileID *int
	require.NoError(t, reopened.Raw("SELECT profile_id FROM dashboards WHERE name = ?", "global dash").Row().Scan(&dashProfileID))
	assert.Nil(t, dashProfileID)
}

func TestMigrateProfiles_GlobalQuickStartPinSurvivesRestart(t *testing.T) {
	db, err := New("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()
	require.NoError(t, db.Create(&model.User{ID: 1, Name: "a"}).Error)
	_, err = EnsureDefaultProfile(db, 1)
	require.NoError(t, err)
	require.NoError(t, db.Exec("DELETE FROM schema_markers").Error)
	require.NoError(t, db.Create(&model.QuickStartPin{UserID: 1, CreateGlobal: true}).Error)
	require.NoError(t, migrateProfiles(db))
	require.NoError(t, migrateProfiles(db))

	var profileID *int
	require.NoError(t, db.Raw("SELECT profile_id FROM quick_start_pins WHERE user_id = 1").Row().Scan(&profileID))
	assert.Nil(t, profileID)
}

func TestMigrateProfiles_ReturnsError(t *testing.T) {
	db, err := New("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()
	require.NoError(t, db.Create(&model.User{ID: 1, Name: "a"}).Error)
	require.NoError(t, db.Exec("DROP TABLE profiles").Error)

	assert.Error(t, migrateProfiles(db))
}

func TestEnsureDefaultProfile_CreatesOnlyOnce(t *testing.T) {
	db, err := New("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()
	require.NoError(t, db.Create(&model.User{ID: 1, Name: "a"}).Error)

	p1, err := EnsureDefaultProfile(db, 1)
	require.NoError(t, err)
	assert.Equal(t, "Default", p1.Name)
	p2, err := EnsureDefaultProfile(db, 1)
	require.NoError(t, err)
	assert.Equal(t, p1.ID, p2.ID)
	var count int
	require.NoError(t, db.Model(new(model.Profile)).Count(&count).Error)
	assert.Equal(t, 1, count)
}
