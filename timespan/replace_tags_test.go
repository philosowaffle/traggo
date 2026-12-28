package timespan

import (
	"testing"

	"github.com/philosowaffle/traggo/model"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func TestReplace_simple(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewTagDefinition("old")
	user.NewTagDefinition("new")
	ts := user.TimeSpan("2019-06-11T18:00:00Z", "2019-06-11T18:00:00Z")
	ts.Tag("old", "1")

	resolver := ResolverForTimeSpan{DB: db.DB}

	_, err := resolver.ReplaceTimeSpanTags(fake.User(1),
		gqlmodel.InputTimeSpanTag{Key: "old", Value: "1"},
		gqlmodel.InputTimeSpanTag{Key: "new", Value: "1.0"},
		gqlmodel.InputReplaceOptions{Override: gqlmodel.OverrideModeDiscard})
	require.NoError(t, err)

	ts.AssertHasTag("new", "1.0", true)
	ts.AssertHasTag("old", "1", false)
}

func TestReplace_discard(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewTagDefinition("old")
	user.NewTagDefinition("new")
	ts := user.TimeSpan("2019-06-11T18:00:00Z", "2019-06-11T18:00:00Z")
	ts.Tag("old", "1")
	ts.Tag("new", "2.0")

	resolver := ResolverForTimeSpan{DB: db.DB}

	_, err := resolver.ReplaceTimeSpanTags(fake.User(1),
		gqlmodel.InputTimeSpanTag{Key: "old", Value: "1"},
		gqlmodel.InputTimeSpanTag{Key: "new", Value: "1.0"},
		gqlmodel.InputReplaceOptions{Override: gqlmodel.OverrideModeDiscard})
	require.NoError(t, err)

	ts.AssertHasTag("new", "2.0", true)
	ts.AssertHasTag("new", "1.0", true)
	ts.AssertHasTagIgnoreValue("old", false)
}

func TestReplace_override(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewTagDefinition("old")
	user.NewTagDefinition("new")
	ts := user.TimeSpan("2019-06-11T18:00:00Z", "2019-06-11T18:00:00Z")
	ts.Tag("old", "1")
	ts.Tag("new", "2.0")

	resolver := ResolverForTimeSpan{DB: db.DB}

	_, err := resolver.ReplaceTimeSpanTags(fake.User(1),
		gqlmodel.InputTimeSpanTag{Key: "old", Value: "1"},
		gqlmodel.InputTimeSpanTag{Key: "new", Value: "1.0"},
		gqlmodel.InputReplaceOptions{Override: gqlmodel.OverrideModeOverride})
	require.NoError(t, err)

	ts.AssertHasTag("new", "2.0", true)
	ts.AssertHasTag("new", "1.0", true)
	ts.AssertHasTagIgnoreValue("old", false)
}

func TestReplace_multiuser(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(1)
	right := db.User(2)

	left.NewTagDefinition("old")
	left.NewTagDefinition("new")
	right.NewTagDefinition("old")
	right.NewTagDefinition("new")
	leftTs := left.TimeSpan("2019-06-11T18:00:00Z", "2019-06-11T18:00:00Z")
	leftTs.Tag("old", "1")
	leftTs.Tag("new", "2.0")
	rightTs := right.TimeSpan("2019-06-11T18:00:00Z", "2019-06-11T18:00:00Z")
	rightTs.Tag("old", "1")
	rightTs.Tag("new", "2.0")

	resolver := ResolverForTimeSpan{DB: db.DB}

	_, err := resolver.ReplaceTimeSpanTags(fake.User(1),
		gqlmodel.InputTimeSpanTag{Key: "old", Value: "1"},
		gqlmodel.InputTimeSpanTag{Key: "new", Value: "1.0"},
		gqlmodel.InputReplaceOptions{Override: gqlmodel.OverrideModeOverride})
	require.NoError(t, err)

	leftTs.AssertHasTag("new", "2.0", true)
	leftTs.AssertHasTag("new", "1.0", true)
	leftTs.AssertHasTagIgnoreValue("old", false)
	rightTs.AssertHasTag("old", "1", true)
	rightTs.AssertHasTag("new", "2.0", true)
}

func TestReplace_sameKey_keepsOtherValues(t *testing.T) {
	for _, override := range []gqlmodel.OverrideMode{gqlmodel.OverrideModeDiscard, gqlmodel.OverrideModeOverride} {
		t.Run(string(override), func(t *testing.T) {
			db := test.InMemoryDB(t)
			defer db.Close()
			user := db.User(1)
			user.NewTagDefinition("pet")
			ts := user.TimeSpan("2019-06-11T18:00:00Z", "2019-06-11T18:00:00Z")
			ts.Tag("pet", "a")
			ts.Tag("pet", "c")

			resolver := ResolverForTimeSpan{DB: db.DB}
			_, err := resolver.ReplaceTimeSpanTags(fake.User(1),
				gqlmodel.InputTimeSpanTag{Key: "pet", Value: "a"},
				gqlmodel.InputTimeSpanTag{Key: "pet", Value: "b"},
				gqlmodel.InputReplaceOptions{Override: override})
			require.NoError(t, err)

			ts.AssertHasTag("pet", "b", true)
			ts.AssertHasTag("pet", "c", true)
			ts.AssertHasTag("pet", "a", false)
		})
	}
}

func TestReplace_existingTo_createsNoDuplicate(t *testing.T) {
	for _, override := range []gqlmodel.OverrideMode{gqlmodel.OverrideModeDiscard, gqlmodel.OverrideModeOverride} {
		t.Run(string(override), func(t *testing.T) {
			db := test.InMemoryDB(t)
			defer db.Close()
			user := db.User(1)
			user.NewTagDefinition("pet")
			ts := user.TimeSpan("2019-06-11T18:00:00Z", "2019-06-11T18:00:00Z")
			ts.Tag("pet", "a")
			ts.Tag("pet", "b")

			resolver := ResolverForTimeSpan{DB: db.DB}
			_, err := resolver.ReplaceTimeSpanTags(fake.User(1),
				gqlmodel.InputTimeSpanTag{Key: "pet", Value: "a"},
				gqlmodel.InputTimeSpanTag{Key: "pet", Value: "b"},
				gqlmodel.InputReplaceOptions{Override: override})
			require.NoError(t, err)

			ts.AssertHasTag("pet", "b", true)
			ts.AssertHasTag("pet", "a", false)
			var count int
			db.Model(new(model.TimeSpanTag)).
				Where("time_span_id = ? AND "+"key"+" = ? AND string_value = ?", ts.TimeSpan.ID, "pet", "b").
				Count(&count)
			require.Equal(t, 1, count)
		})
	}
}

func TestReplace_fromEqualsTo_isNoop(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewTagDefinition("pet")
	ts := user.TimeSpan("2019-06-11T18:00:00Z", "2019-06-11T18:00:00Z")
	ts.Tag("pet", "a")

	resolver := ResolverForTimeSpan{DB: db.DB}
	_, err := resolver.ReplaceTimeSpanTags(fake.User(1),
		gqlmodel.InputTimeSpanTag{Key: "pet", Value: "a"},
		gqlmodel.InputTimeSpanTag{Key: "pet", Value: "a"},
		gqlmodel.InputReplaceOptions{Override: gqlmodel.OverrideModeOverride})
	require.NoError(t, err)

	ts.AssertHasTag("pet", "a", true)
}
