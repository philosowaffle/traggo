package setting

import (
	"context"
	"testing"
	"time"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func TestGet_noUser(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	settings, err := Get(context.Background(), db.DB)
	require.NoError(t, err)
	require.Equal(t, model.ThemeGruvboxDark, settings.Theme)
	require.Equal(t, model.DurationFormatDays, settings.DurationFormat)
	require.Equal(t, model.CalendarEntryColorGenerated, settings.CalendarEntryColor)
}

func TestGet_user_noSettings(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(1)

	settings, err := Get(fake.User(1), db.DB)
	require.NoError(t, err)
	require.Equal(t, model.ThemeGruvboxDark, settings.Theme)
	require.Equal(t, model.DurationFormatDays, settings.DurationFormat)
	require.Equal(t, model.CalendarEntryColorGenerated, settings.CalendarEntryColor)
}

func TestGet_user(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(1)
	db.Save(&model.UserSetting{
		UserID:            1,
		Theme:             model.ThemeGruvboxLight,
		DateLocale:        model.DateLocaleGerman,
		FirstDayOfTheWeek: time.Sunday.String(),
	})

	settings, err := Get(fake.User(1), db.DB)
	require.NoError(t, err)
	require.Equal(t, model.ThemeGruvboxLight, settings.Theme)
}
