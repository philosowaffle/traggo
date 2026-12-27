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
	db.User(1)
	db.User(2)
	resolver := ResolverForTag{DB: db.DB}
	db.Create(&model.TagDefinition{Key: "project", Color: "#fff", UserID: 1})
	db.Create(&model.TagDefinition{Key: "project2", Color: "#fff", UserID: 2})
	db.Create(&model.TagDefinition{Key: "priority", Color: "#fff", UserID: 1})
	db.Create(&model.TagDefinition{Key: "wood", Color: "#fff", UserID: 1})

	tags, err := resolver.SuggestTag(fake.User(1), "pr")

	require.Nil(t, err)
	expected := []*gqlmodel.TagDefinition{
		{Key: "project", Color: "#fff"},
		{Key: "priority", Color: "#fff"},
	}
	require.Equal(t, expected, tags)
}

func TestGQL_SuggestTag_noMatchingTags(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(1)
	resolver := ResolverForTag{DB: db.DB}
	db.Create(&model.TagDefinition{Key: "project", Color: "#fff", UserID: 1})
	db.Create(&model.TagDefinition{Key: "wood", Color: "#fff", UserID: 1})

	tags, err := resolver.SuggestTag(fake.User(1), "fire")

	require.Nil(t, err)
	expected := []*gqlmodel.TagDefinition{}
	require.Equal(t, expected, tags)
}

func TestGQL_SuggestTag_returnsDescription(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(1)
	resolver := ResolverForTag{DB: db.DB}
	db.Create(&model.TagDefinition{Key: "project", Color: "#fff", Description: "Work projects", UserID: 1})

	tags, err := resolver.SuggestTag(fake.User(1), "pr")

	require.Nil(t, err)
	require.Equal(t, []*gqlmodel.TagDefinition{
		{Key: "project", Color: "#fff", Description: "Work projects"},
	}, tags)
}
