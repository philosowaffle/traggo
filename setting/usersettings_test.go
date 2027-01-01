package setting

import (
	"testing"
	"time"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

const (
	invalidInternalWeekday = time.Weekday(100)
	invalidExternalWeekday = gqlmodel.WeekDay("abc")
)

func TestSettingsResolver(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	db.User(1)

	resolver := &ResolverForSettings{DB: db.DB}

	settings, err := resolver.UserSettings(fake.User(1))
	require.NoError(t, err)
	require.Equal(t, gqlmodel.ThemeGruvboxDark, settings.Theme)
	require.Equal(t, gqlmodel.DurationFormatDays, settings.DurationFormat)
	require.Equal(t, gqlmodel.CalendarEntryColorGenerated, settings.CalendarEntryColor)

	_, err = resolver.SetUserSettings(fake.User(1), gqlmodel.InputUserSettings{
		Theme:              gqlmodel.ThemeGruvboxLight,
		DateLocale:         gqlmodel.DateLocaleGerman,
		FirstDayOfTheWeek:  gqlmodel.WeekDayWednesday,
		DateTimeInputStyle: gqlmodel.DateTimeInputStyleFancy,
		DurationFormat:     gqlmodel.DurationFormatHours,
		CalendarEntryColor: gqlmodel.CalendarEntryColorTag,
	})
	require.NoError(t, err)

	settings, err = resolver.UserSettings(fake.User(1))
	require.NoError(t, err)
	require.Equal(t, &gqlmodel.UserSettings{
		Theme:              gqlmodel.ThemeGruvboxLight,
		DateLocale:         gqlmodel.DateLocaleGerman,
		FirstDayOfTheWeek:  gqlmodel.WeekDayWednesday,
		DateTimeInputStyle: gqlmodel.DateTimeInputStyleFancy,
		DurationFormat:     gqlmodel.DurationFormatHours,
		CalendarEntryColor: gqlmodel.CalendarEntryColorTag,
	}, settings)
}

func TestSettingsResolverISO8601(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	db.User(1)

	resolver := &ResolverForSettings{DB: db.DB}

	_, err := resolver.SetUserSettings(fake.User(1), gqlmodel.InputUserSettings{
		Theme:              gqlmodel.ThemeGruvboxLight,
		DateLocale:         gqlmodel.DateLocaleIso8601,
		FirstDayOfTheWeek:  gqlmodel.WeekDayMonday,
		DateTimeInputStyle: gqlmodel.DateTimeInputStyleFancy,
		DurationFormat:     gqlmodel.DurationFormatDays,
		CalendarEntryColor: gqlmodel.CalendarEntryColorGenerated,
	})
	require.NoError(t, err)

	settings, err := resolver.UserSettings(fake.User(1))
	require.NoError(t, err)
	require.Equal(t, gqlmodel.DateLocaleIso8601, settings.DateLocale)
}

func TestDateLocaleConvert(t *testing.T) {
	for _, locale := range gqlmodel.AllDateLocale {
		require.Equal(t, locale, toExternalDateLocale(toInternalDateLocale(locale)))
	}
}

func TestWeekDayConvert(t *testing.T) {
	for _, day := range gqlmodel.AllWeekDay {
		require.Equal(t, day, toExternalWeekday(toInternalWeekday(day)))
	}
	require.Panics(t, func() {
		toInternalWeekday(invalidExternalWeekday)
	})
	require.Panics(t, func() {
		toExternalWeekday(invalidInternalWeekday)
	})
}

func TestShouldHandleInvalidInputs(t *testing.T) {
	toExternalTheme("aoeuaoeu")
	toInternalTheme("aoeuaoeu")
	toExternalDateLocale("aeu")
	toInternalDateLocale("aoeu")
	toExternalDateTimeInputStyle("aoeu")
	toInternalDateTimeInputStyle("aoeu")
	toExternalDurationFormat("aoeu")
	toInternalDurationFormat("aoeu")
	toExternalCalendarEntryColor("aoeu")
	toInternalCalendarEntryColor("aoeu")

	require.Equal(t, gqlmodel.DurationFormatDays, toExternalDurationFormat(""))
	require.Equal(t, model.DurationFormatDays, toInternalDurationFormat(""))
	require.Equal(t, gqlmodel.CalendarEntryColorGenerated, toExternalCalendarEntryColor(""))
	require.Equal(t, model.CalendarEntryColorGenerated, toInternalCalendarEntryColor(""))
}

func TestCalendarEntryColorPreUpgradeRowDefaultsToGenerated(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	db.User(1)
	db.Save(&model.UserSetting{UserID: 1, Theme: model.ThemeGruvboxDark})

	resolver := &ResolverForSettings{DB: db.DB}
	settings, err := resolver.UserSettings(fake.User(1))
	require.NoError(t, err)
	require.Equal(t, gqlmodel.CalendarEntryColorGenerated, settings.CalendarEntryColor)
}

func TestCalendarEntryColorConvert(t *testing.T) {
	for _, color := range gqlmodel.AllCalendarEntryColor {
		require.Equal(t, color, toExternalCalendarEntryColor(toInternalCalendarEntryColor(color)))
	}
}
