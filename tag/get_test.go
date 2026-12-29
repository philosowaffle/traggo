package tag

import (
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func TestGQL_Tags(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	right := db.User(2)
	left.NewTagDefinition("my tag")
	left.NewTagDefinition("my tag 2")
	left.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z").Tag("my tag", "value")
	left.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z").Tag("my tag", "value").Tag("my tag 2", "v")
	left.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z").Tag("my tag", "value").Tag("my tag 2", "v")
	right.NewTagDefinition("my tag")
	right.NewTagDefinition("my tag 2")
	right.NewTagDefinition("my tag 5")
	right.TimeSpan("2009-06-30T18:30:00Z", "2009-06-30T18:40:00Z").Tag("my tag", "value").Tag("my tag 2", "v")

	resolver := ResolverForTag{DB: db.DB}
	tags, err := resolver.Tags(fake.User(left.User.ID))

	require.Nil(t, err)
	expected := []*gqlmodel.TagDefinition{
		{Key: "my tag", Usages: 3, ProfileID: test.IntPtr(left.Profile.ID), Overrides: []*gqlmodel.TagProfileOverride{}},
		{Key: "my tag 2", Usages: 2, ProfileID: test.IntPtr(left.Profile.ID), Overrides: []*gqlmodel.TagProfileOverride{}},
	}
	require.Equal(t, expected, tags)
}

func TestGQL_Tags_returnsDescription(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	db.Create(&model.TagDefinition{Key: "with", Color: "#fff", Description: "has one", UserID: left.User.ID, ProfileID: test.IntPtr(left.Profile.ID)})
	db.Create(&model.TagDefinition{Key: "without", Color: "#fff", UserID: left.User.ID, ProfileID: test.IntPtr(left.Profile.ID)})

	resolver := ResolverForTag{DB: db.DB}
	tags, err := resolver.Tags(fake.User(left.User.ID))

	require.Nil(t, err)
	require.Equal(t, []*gqlmodel.TagDefinition{
		{Key: "with", Color: "#fff", Description: "has one", ProfileID: test.IntPtr(left.Profile.ID), Overrides: []*gqlmodel.TagProfileOverride{}},
		{Key: "without", Color: "#fff", Description: "", ProfileID: test.IntPtr(left.Profile.ID), Overrides: []*gqlmodel.TagProfileOverride{}},
	}, tags)
}

func TestGQL_Tags_existingRowWithNullDescriptionReadsEmpty(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	require.NoError(t, db.Exec("INSERT INTO tag_definitions (key, user_id, profile_id, color, description) VALUES (?, ?, ?, ?, NULL)", "legacy", left.User.ID, left.Profile.ID, "#fff").Error)

	resolver := ResolverForTag{DB: db.DB}
	tags, err := resolver.Tags(fake.User(left.User.ID))

	require.Nil(t, err)
	require.Equal(t, []*gqlmodel.TagDefinition{
		{Key: "legacy", Color: "#fff", Description: "", ProfileID: test.IntPtr(left.Profile.ID), Overrides: []*gqlmodel.TagProfileOverride{}},
	}, tags)
}
