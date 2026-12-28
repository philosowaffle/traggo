package quickadd

import (
	"strconv"
	"strings"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func inputTags(pairs ...string) []*gqlmodel.InputTimeSpanTag {
	result := []*gqlmodel.InputTimeSpanTag{}
	for i := 0; i+1 < len(pairs); i += 2 {
		result = append(result, &gqlmodel.InputTimeSpanTag{Key: pairs[i], Value: pairs[i+1]})
	}
	return result
}

func TestQuickAddTagSets_onlyOwnInCreationOrder(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	left := db.User(5)
	right := db.User(2)
	left.NewTagDefinition("project")
	right.NewTagDefinition("project")
	left.QuickAddTagSet("first",
		model.QuickAddTagSetTag{Key: "project", StringValue: "b"},
		model.QuickAddTagSetTag{Key: "project", StringValue: "a"},
	)
	left.QuickAddTagSet("second", model.QuickAddTagSetTag{Key: "project", StringValue: "c"})
	right.QuickAddTagSet("other", model.QuickAddTagSetTag{Key: "project", StringValue: "x"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	sets, err := resolver.QuickAddTagSets(fake.User(5))
	require.NoError(t, err)
	require.Len(t, sets, 2)
	require.Equal(t, "first", sets[0].Name)
	require.Equal(t, "second", sets[1].Name)
	// Saved tag order is preserved.
	require.Equal(t, []*gqlmodel.TimeSpanTag{
		{Key: "project", Value: "b"},
		{Key: "project", Value: "a"},
	}, sets[0].Tags)
	require.Less(t, sets[0].ID, sets[1].ID)
}

func TestQuickAddTagSets_emptyReturnsEmptySlice(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForQuickAdd{DB: db.DB}
	sets, err := resolver.QuickAddTagSets(fake.User(5))
	require.NoError(t, err)
	require.NotNil(t, sets)
	require.Empty(t, sets)
}

func TestCreateQuickAddTagSet_validation(t *testing.T) {
	tests := []struct {
		name    string
		setName string
		tags    []*gqlmodel.InputTimeSpanTag
		wantErr string
	}{
		{
			name:    "empty name",
			setName: "",
			tags:    inputTags("project", "traggo"),
			wantErr: "name must not be empty",
		},
		{
			name:    "whitespace-only name",
			setName: "   ",
			tags:    inputTags("project", "traggo"),
			wantErr: "name must not be empty",
		},
		{
			name:    "name too long",
			setName: strings.Repeat("a", 51),
			tags:    inputTags("project", "traggo"),
			wantErr: "name must be at most 50 characters",
		},
		{
			name:    "case-insensitive duplicate name",
			setName: "existing",
			tags:    inputTags("project", "traggo"),
			wantErr: "quick-add item 'existing' already exists",
		},
		{
			name:    "duplicate name in different case",
			setName: "EXISTING ",
			tags:    inputTags("project", "traggo"),
			wantErr: "quick-add item 'EXISTING' already exists",
		},
		{
			name:    "zero tags",
			setName: "no tags",
			tags:    nil,
			wantErr: "at least one tag is required",
		},
		{
			name:    "duplicate key:value",
			setName: "dup pair",
			tags:    inputTags("project", "a", "project", "a"),
			wantErr: "tag 'project:a' is present multiple times",
		},
		{
			name:    "unknown key",
			setName: "unknown",
			tags:    inputTags("nope", "a"),
			wantErr: "tag 'nope' does not exist",
		},
		{
			name:    "empty value",
			setName: "empty value",
			tags:    inputTags("project", "  "),
			wantErr: "tag 'project' has an invalid value",
		},
		{
			name:    "value with whitespace",
			setName: "space value",
			tags:    inputTags("project", "a b"),
			wantErr: "tag 'project' has an invalid value",
		},
		{
			name:    "value with colon",
			setName: "colon value",
			tags:    inputTags("project", "a:b"),
			wantErr: "tag 'project' has an invalid value",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			db := test.InMemoryDB(t)
			defer db.Close()
			user := db.User(5)
			user.NewTagDefinition("project")
			user.QuickAddTagSet("existing", model.QuickAddTagSetTag{Key: "project", StringValue: "a"})

			resolver := ResolverForQuickAdd{DB: db.DB}
			_, err := resolver.CreateQuickAddTagSet(fake.User(5), testCase.setName, testCase.tags)
			require.EqualError(t, err, testCase.wantErr)
		})
	}
}

func TestCreateQuickAddTagSet_success(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("project")
	user.NewTagDefinition("client")

	resolver := ResolverForQuickAdd{DB: db.DB}
	created, err := resolver.CreateQuickAddTagSet(fake.User(5), "  My item  ", inputTags("client", " acme ", "project", "traggo"))
	require.NoError(t, err)
	require.Equal(t, "My item", created.Name)
	require.Equal(t, []*gqlmodel.TimeSpanTag{
		{Key: "client", Value: "acme"},
		{Key: "project", Value: "traggo"},
	}, created.Tags)

	sets, err := resolver.QuickAddTagSets(fake.User(5))
	require.NoError(t, err)
	require.Len(t, sets, 1)
	require.Equal(t, "My item", sets[0].Name)
	require.Equal(t, created.Tags, sets[0].Tags)
}

func TestUpdateQuickAddTagSet_successReplacesTagsInOrder(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("project")
	user.NewTagDefinition("client")
	existing := user.QuickAddTagSet("first", model.QuickAddTagSetTag{Key: "project", StringValue: "a"})
	user.QuickAddTagSet("second", model.QuickAddTagSetTag{Key: "project", StringValue: "b"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	// Own name is allowed (case change / trim).
	updated, err := resolver.UpdateQuickAddTagSet(fake.User(5), existing.QuickAddTagSet.ID, " First ", inputTags("client", "acme", "project", "traggo"))
	require.NoError(t, err)
	require.Equal(t, existing.QuickAddTagSet.ID, updated.ID)
	require.Equal(t, "First", updated.Name)
	require.Equal(t, []*gqlmodel.TimeSpanTag{
		{Key: "client", Value: "acme"},
		{Key: "project", Value: "traggo"},
	}, updated.Tags)

	existing.AssertHasTag("project", "a", false)
	existing.AssertHasTag("client", "acme", true).AssertHasTag("project", "traggo", true)

	sets, err := resolver.QuickAddTagSets(fake.User(5))
	require.NoError(t, err)
	require.Len(t, sets, 2)
	require.Equal(t, "second", sets[1].Name)
}

func TestUpdateQuickAddTagSet_rejectsOtherItemName(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("project")
	existing := user.QuickAddTagSet("first", model.QuickAddTagSetTag{Key: "project", StringValue: "a"})
	user.QuickAddTagSet("second", model.QuickAddTagSetTag{Key: "project", StringValue: "b"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	_, err := resolver.UpdateQuickAddTagSet(fake.User(5), existing.QuickAddTagSet.ID, "SECOND", inputTags("project", "traggo"))
	require.EqualError(t, err, "quick-add item 'SECOND' already exists")
	existing.AssertHasTag("project", "a", true)
}

func TestUpdateQuickAddTagSet_validation(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("project")
	existing := user.QuickAddTagSet("first", model.QuickAddTagSetTag{Key: "project", StringValue: "a"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	_, err := resolver.UpdateQuickAddTagSet(fake.User(5), existing.QuickAddTagSet.ID, "", inputTags("project", "traggo"))
	require.EqualError(t, err, "name must not be empty")
	_, err = resolver.UpdateQuickAddTagSet(fake.User(5), existing.QuickAddTagSet.ID, "first", nil)
	require.EqualError(t, err, "at least one tag is required")
	_, err = resolver.UpdateQuickAddTagSet(fake.User(5), existing.QuickAddTagSet.ID, "first", inputTags("nope", "a"))
	require.EqualError(t, err, "tag 'nope' does not exist")
}

func TestUpdateQuickAddTagSet_rejectsOtherUsersItem(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	other := db.User(2)
	user.NewTagDefinition("project")
	other.NewTagDefinition("project")
	otherSet := other.QuickAddTagSet("other", model.QuickAddTagSetTag{Key: "project", StringValue: "a"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	_, err := resolver.UpdateQuickAddTagSet(fake.User(5), otherSet.QuickAddTagSet.ID, "hacked", inputTags("project", "traggo"))
	require.EqualError(t, err, "quick-add item with id "+strconv.Itoa(otherSet.QuickAddTagSet.ID)+" does not exist")
	otherSet.AssertHasTag("project", "a", true)
}

func TestRemoveQuickAddTagSet_removesItemAndTags(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("project")
	existing := user.QuickAddTagSet("first", model.QuickAddTagSetTag{Key: "project", StringValue: "a"})
	remaining := user.QuickAddTagSet("second", model.QuickAddTagSetTag{Key: "project", StringValue: "b"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	removed, err := resolver.RemoveQuickAddTagSet(fake.User(5), existing.QuickAddTagSet.ID)
	require.NoError(t, err)
	require.Equal(t, "first", removed.Name)
	require.Equal(t, []*gqlmodel.TimeSpanTag{{Key: "project", Value: "a"}}, removed.Tags)

	existing.AssertExists(false)
	remaining.AssertExists(true).AssertHasTag("project", "b", true)
	var tagCount int
	db.Model(new(model.QuickAddTagSetTag)).Where(&model.QuickAddTagSetTag{QuickAddTagSetID: existing.QuickAddTagSet.ID}).Count(&tagCount)
	require.Equal(t, 0, tagCount)

	sets, err := resolver.QuickAddTagSets(fake.User(5))
	require.NoError(t, err)
	require.Len(t, sets, 1)
	require.Equal(t, "second", sets[0].Name)
}

func TestRemoveQuickAddTagSet_rejectsOtherUsersItem(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	other := db.User(2)
	otherSet := other.QuickAddTagSet("other", model.QuickAddTagSetTag{Key: "project", StringValue: "a"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	_, err := resolver.RemoveQuickAddTagSet(fake.User(5), otherSet.QuickAddTagSet.ID)
	require.EqualError(t, err, "quick-add item with id "+strconv.Itoa(otherSet.QuickAddTagSet.ID)+" does not exist")
	otherSet.AssertExists(true).AssertHasTag("project", "a", true)
}

func TestCreateQuickAddTagSet_allowsMultipleValuesForSameKey(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("project")

	resolver := ResolverForQuickAdd{DB: db.DB}
	created, err := resolver.CreateQuickAddTagSet(fake.User(5), "two values", inputTags("project", "a", "project", "b"))
	require.NoError(t, err)
	require.Equal(t, []*gqlmodel.TimeSpanTag{
		{Key: "project", Value: "a"},
		{Key: "project", Value: "b"},
	}, created.Tags)
}
