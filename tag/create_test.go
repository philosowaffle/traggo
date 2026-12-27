package tag

import (
	"strings"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGQL_CreateTag_succeeds_addsTag(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	tag, err := resolver.CreateTag(fake.User(5), "new_tag", "#fff", nil)

	require.Nil(t, err)
	expected := &gqlmodel.TagDefinition{
		Key:       "new_tag",
		Color:     "#fff",
		ProfileID: 1,
	}
	require.Equal(t, expected, tag)
	assertTagExist(t, db, model.TagDefinition{
		Key:       "new_tag",
		Color:     "#fff",
		UserID:    5,
		ProfileID: 1,
	})
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_fails_tagAlreadyExists(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TagDefinition{Key: "existing_tag", Color: "#fff", UserID: 5, ProfileID: 1})

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "existing_tag", "#fff", nil)

	require.EqualError(t, err, "tag with key 'existing_tag' does already exist")
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_fails_tagAlreadyExists_caseInsensitive(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TagDefinition{Key: "tag", Color: "#fff", UserID: 5, ProfileID: 1})

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "Tag", "#fff", nil)

	require.EqualError(t, err, "tag with key 'tag' does already exist")
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_succeeds_existingTagForOtherUser(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(4)
	db.User(5)
	db.Create(&model.TagDefinition{Key: "existing_tag", Color: "#fff", UserID: 4, ProfileID: 1})

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "existing_tag", "#xxx", nil)

	assert.Nil(t, err)
	assertTagCount(t, db, 2)
	assertTagExist(t, db, model.TagDefinition{
		Key:       "existing_tag",
		Color:     "#xxx",
		UserID:    5,
		ProfileID: 2,
	})
}

func TestGQL_CreateTag_fails_empty(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "", "#fff", nil)

	require.EqualError(t, err, "tag must not be empty")
	assertTagCount(t, db, 0)
}

func TestGQL_CreateTag_fails_includes_space(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "test tag", "#fff", nil)

	require.EqualError(t, err, "tag must not contain spaces")
	assertTagCount(t, db, 0)
}

func TestGQL_CreateTag_withDescription(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	description := "  Work projects  "
	tag, err := resolver.CreateTag(fake.User(5), "project", "#fff", &description)

	require.Nil(t, err)
	expected := &gqlmodel.TagDefinition{
		Key:         "project",
		Color:       "#fff",
		Description: "Work projects",
		ProfileID:   1,
	}
	require.Equal(t, expected, tag)
	assertTagExist(t, db, model.TagDefinition{
		Key:         "project",
		Color:       "#fff",
		Description: "Work projects",
		UserID:      5,
		ProfileID:   1,
	})
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_withoutDescription_storesEmpty(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	tag, err := resolver.CreateTag(fake.User(5), "project", "#fff", nil)

	require.Nil(t, err)
	require.Equal(t, "", tag.Description)
	assertTagExist(t, db, model.TagDefinition{
		Key:         "project",
		Color:       "#fff",
		Description: "",
		UserID:      5,
		ProfileID:   1,
	})
}

func TestGQL_CreateTag_fails_descriptionTooLong(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	description := strings.Repeat("é", 256)
	_, err := resolver.CreateTag(fake.User(5), "project", "#fff", &description)

	require.EqualError(t, err, "tag description must not be longer than 255 characters")
	assertTagCount(t, db, 0)
}

func TestGQL_CreateTag_descriptionAtLimitCountsRunes(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	description := strings.Repeat("é", 255)
	tag, err := resolver.CreateTag(fake.User(5), "project", "#fff", &description)

	require.Nil(t, err)
	require.Equal(t, description, tag.Description)
	assertTagCount(t, db, 1)
}
