package tag

import (
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func TestGQL_SuggestTag_matchesTags(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u1 := db.User(1)
	db.User(2)
	resolver := ResolverForTag{DB: db.DB}
	db.Create(&model.TagDefinition{Key: "project", Color: "#fff", UserID: 1, ProfileID: test.IntPtr(u1.Profile.ID)})
	db.Create(&model.TagDefinition{Key: "project2", Color: "#fff", UserID: 2, ProfileID: test.IntPtr(2)})
	db.Create(&model.TagDefinition{Key: "priority", Color: "#fff", UserID: 1, ProfileID: test.IntPtr(u1.Profile.ID)})
	db.Create(&model.TagDefinition{Key: "wood", Color: "#fff", UserID: 1, ProfileID: test.IntPtr(u1.Profile.ID)})

	tags, err := resolver.SuggestTag(fake.User(1), "pr")

	require.Nil(t, err)
	expected := []*gqlmodel.TagDefinition{
		{Key: "project", Color: "#fff", ProfileID: test.IntPtr(u1.Profile.ID), Overrides: []*gqlmodel.TagProfileOverride{}},
		{Key: "priority", Color: "#fff", ProfileID: test.IntPtr(u1.Profile.ID), Overrides: []*gqlmodel.TagProfileOverride{}},
	}
	require.Equal(t, expected, tags)
}

func TestGQL_SuggestTag_noMatchingTags(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u1 := db.User(1)
	resolver := ResolverForTag{DB: db.DB}
	db.Create(&model.TagDefinition{Key: "project", Color: "#fff", UserID: 1, ProfileID: test.IntPtr(u1.Profile.ID)})
	db.Create(&model.TagDefinition{Key: "wood", Color: "#fff", UserID: 1, ProfileID: test.IntPtr(u1.Profile.ID)})

	tags, err := resolver.SuggestTag(fake.User(1), "fire")

	require.Nil(t, err)
	expected := []*gqlmodel.TagDefinition{}
	require.Equal(t, expected, tags)
}

func TestGQL_SuggestTag_returnsDescription(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	u1 := db.User(1)
	resolver := ResolverForTag{DB: db.DB}
	db.Create(&model.TagDefinition{Key: "project", Color: "#fff", Description: "Work projects", UserID: 1, ProfileID: test.IntPtr(u1.Profile.ID)})

	tags, err := resolver.SuggestTag(fake.User(1), "pr")

	require.Nil(t, err)
	require.Equal(t, []*gqlmodel.TagDefinition{
		{Key: "project", Color: "#fff", Description: "Work projects", ProfileID: test.IntPtr(u1.Profile.ID), Overrides: []*gqlmodel.TagProfileOverride{}},
	}, tags)
}
