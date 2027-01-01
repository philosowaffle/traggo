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
	tag, err := resolver.CreateTag(fake.User(5), "new_tag", "#fff", nil, nil)

	require.Nil(t, err)
	expected := &gqlmodel.TagDefinition{
		Key:       "new_tag",
		Color:     "#fff",
		ProfileID: test.IntPtr(1),
		Overrides: []*gqlmodel.TagProfileOverride{},
	}
	require.Equal(t, expected, tag)
	assertTagExist(t, db, model.TagDefinition{
		Key:       "new_tag",
		Color:     "#fff",
		UserID:    5,
		ProfileID: test.IntPtr(1),
	})
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_fails_tagAlreadyExists(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TagDefinition{Key: "existing_tag", Color: "#fff", UserID: 5, ProfileID: test.IntPtr(1)})

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "existing_tag", "#fff", nil, nil)

	require.EqualError(t, err, "tag with key 'existing_tag' does already exist")
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_fails_tagAlreadyExists_caseInsensitive(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TagDefinition{Key: "tag", Color: "#fff", UserID: 5, ProfileID: test.IntPtr(1)})

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "Tag", "#fff", nil, nil)

	require.EqualError(t, err, "tag with key 'tag' does already exist")
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_succeeds_existingTagForOtherUser(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(4)
	db.User(5)
	db.Create(&model.TagDefinition{Key: "existing_tag", Color: "#fff", UserID: 4, ProfileID: test.IntPtr(1)})

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "existing_tag", "#123", nil, nil)

	assert.Nil(t, err)
	assertTagCount(t, db, 2)
	assertTagExist(t, db, model.TagDefinition{
		Key:       "existing_tag",
		Color:     "#123",
		UserID:    5,
		ProfileID: test.IntPtr(2),
	})
}

func TestGQL_CreateTag_fails_empty(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "", "#fff", nil, nil)

	require.EqualError(t, err, "tag must not be empty")
	assertTagCount(t, db, 0)
}

func TestGQL_CreateTag_fails_includes_space(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "test tag", "#fff", nil, nil)

	require.EqualError(t, err, "tag must not contain spaces")
	assertTagCount(t, db, 0)
}

func TestGQL_CreateTag_withDescription(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	description := "  Work projects  "
	tag, err := resolver.CreateTag(fake.User(5), "project", "#fff", &description, nil)

	require.Nil(t, err)
	expected := &gqlmodel.TagDefinition{
		Key:         "project",
		Color:       "#fff",
		Description: "Work projects",
		ProfileID:   test.IntPtr(1),
		Overrides:   []*gqlmodel.TagProfileOverride{},
	}
	require.Equal(t, expected, tag)
	assertTagExist(t, db, model.TagDefinition{
		Key:         "project",
		Color:       "#fff",
		Description: "Work projects",
		UserID:      5,
		ProfileID:   test.IntPtr(1),
	})
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_withoutDescription_storesEmpty(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	tag, err := resolver.CreateTag(fake.User(5), "project", "#fff", nil, nil)

	require.Nil(t, err)
	require.Equal(t, "", tag.Description)
	assertTagExist(t, db, model.TagDefinition{
		Key:         "project",
		Color:       "#fff",
		Description: "",
		UserID:      5,
		ProfileID:   test.IntPtr(1),
	})
}

func TestGQL_CreateTag_fails_descriptionTooLong(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	description := strings.Repeat("é", 256)
	_, err := resolver.CreateTag(fake.User(5), "project", "#fff", &description, nil)

	require.EqualError(t, err, "tag description must not be longer than 255 characters")
	assertTagCount(t, db, 0)
}

func TestGQL_CreateTag_descriptionAtLimitCountsRunes(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	description := strings.Repeat("é", 255)
	tag, err := resolver.CreateTag(fake.User(5), "project", "#fff", &description, nil)

	require.Nil(t, err)
	require.Equal(t, description, tag.Description)
	assertTagCount(t, db, 1)
}

func TestGQL_CreateTag_fails_invalidColor(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	_, err := resolver.CreateTag(fake.User(5), "project", "#xxx", nil, nil)

	require.EqualError(t, err, "tag color must be a hex color like #1a2b3c")
	assertTagCount(t, db, 0)
}

func TestGQL_CreateTag_normalizesColor(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTag{DB: db.DB}
	tag, err := resolver.CreateTag(fake.User(5), "project", " #A1B2C3 ", nil, nil)

	require.Nil(t, err)
	require.Equal(t, "#a1b2c3", tag.Color)
	assertTagExist(t, db, model.TagDefinition{
		Key:       "project",
		Color:     "#a1b2c3",
		UserID:    5,
		ProfileID: test.IntPtr(1),
	})
}

func TestGQL_CreateTag_lookupError(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.DropTable(db.NewScope(&model.TagDefinition{}).TableName())

	resolver := ResolverForTag{DB: db.DB}
	tag, err := resolver.CreateTag(fake.User(5), "new_tag", "#fff", nil, nil)
	require.Nil(t, tag)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "already exist")
}
