package quickadd

import (
	"strconv"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPinQuickStart_profileAndGlobalPinsSortTags(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewTagDefinition("project")
	user.NewTagDefinition("client")

	resolver := ResolverForQuickAdd{DB: db.DB}
	ctx := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	profilePin, err := resolver.PinQuickStart(ctx, inputTags("project", "traggo", "client", "acme", "project", "a"), false)
	require.NoError(t, err)
	assert.False(t, profilePin.Global)
	assert.Equal(t, test.IntPtr(user.Profile.ID), profilePin.ProfileID)
	assert.Equal(t, []*gqlmodel.TimeSpanTag{
		{Key: "client", Value: "acme"},
		{Key: "project", Value: "a"},
		{Key: "project", Value: "traggo"},
	}, profilePin.Tags)

	globalPin, err := resolver.PinQuickStart(ctx, inputTags("project", "traggo"), true)
	require.NoError(t, err)
	assert.True(t, globalPin.Global)
	assert.Nil(t, globalPin.ProfileID)

	// The same set can be pinned both to the profile and globally.
	_, err = resolver.PinQuickStart(ctx, inputTags("project", "traggo"), false)
	require.NoError(t, err)
}

func TestPinQuickStart_rejectsSameScopeDuplicate(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	user.NewTagDefinition("project")
	work.NewTagDefinition("project")

	resolver := ResolverForQuickAdd{DB: db.DB}
	ctxDefault := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	ctxWork := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))

	_, err := resolver.PinQuickStart(ctxDefault, inputTags("project", "traggo"), false)
	require.NoError(t, err)
	_, err = resolver.PinQuickStart(ctxDefault, inputTags("project", "traggo"), false)
	require.EqualError(t, err, "tag set is already pinned")

	// Other profile's pins do not collide.
	_, err = resolver.PinQuickStart(ctxWork, inputTags("project", "traggo"), false)
	require.NoError(t, err)

	_, err = resolver.PinQuickStart(ctxDefault, inputTags("project", "traggo"), true)
	require.NoError(t, err)
	_, err = resolver.PinQuickStart(ctxWork, inputTags("project", "traggo"), true)
	require.EqualError(t, err, "tag set is already pinned")
}

func TestPinQuickStart_validation(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewTagDefinition("project")
	hiddenGlobal := model.TagDefinition{Key: "shared", UserID: 1, Color: "#111", CreateGlobal: true}
	require.NoError(t, db.Create(&hiddenGlobal).Error)
	require.NoError(t, db.Create(&model.TagProfileOverride{
		UserID: 1, ProfileID: user.Profile.ID, Key: "shared", Hidden: true,
	}).Error)

	resolver := ResolverForQuickAdd{DB: db.DB}
	ctx := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))

	_, err := resolver.PinQuickStart(ctx, nil, false)
	require.EqualError(t, err, "at least one tag is required")
	_, err = resolver.PinQuickStart(ctx, inputTags("project", " "), false)
	require.EqualError(t, err, "tag 'project' has an invalid value")
	_, err = resolver.PinQuickStart(ctx, inputTags("missing", "x"), false)
	require.EqualError(t, err, "tag 'missing' does not exist")
	_, err = resolver.PinQuickStart(fake.UserInProfile(1, "all"), inputTags("project", "x"), false)
	require.EqualError(t, err, "select a profile; this action is not available in All profiles")

	// Hidden global tags are accepted.
	pin, err := resolver.PinQuickStart(ctx, inputTags("shared", "x"), false)
	require.NoError(t, err)
	assert.Equal(t, []*gqlmodel.TimeSpanTag{{Key: "shared", Value: "x"}}, pin.Tags)
}

func TestQuickStartPins_scopesAndOrder(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	otherUser := db.User(2)
	user.NewTagDefinition("project")
	work.NewTagDefinition("project")
	otherUser.NewTagDefinition("project")

	defaultPin := user.QuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "default"})
	globalPin := user.GlobalQuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "global"})
	workPin := work.QuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "work"})
	otherUser.QuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "other"})
	otherGlobal := otherUser.GlobalQuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "other-global"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	ctxDefault := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	pins, err := resolver.QuickStartPins(ctxDefault)
	require.NoError(t, err)
	require.Len(t, pins, 2)
	assert.Equal(t, defaultPin.ID, pins[0].ID)
	assert.False(t, pins[0].Global)
	assert.Equal(t, globalPin.ID, pins[1].ID)
	assert.True(t, pins[1].Global)
	assert.NotEqual(t, workPin.ID, pins[0].ID)
	assert.NotEqual(t, otherGlobal.ID, pins[0].ID)
	assert.NotEqual(t, otherGlobal.ID, pins[1].ID)

	ctxWork := fake.UserInProfile(1, strconv.Itoa(work.Profile.ID))
	pins, err = resolver.QuickStartPins(ctxWork)
	require.NoError(t, err)
	require.Len(t, pins, 2)
	assert.Equal(t, globalPin.ID, pins[0].ID)
	assert.Equal(t, workPin.ID, pins[1].ID)
	assert.NotEqual(t, otherGlobal.ID, pins[0].ID)
	assert.NotEqual(t, otherGlobal.ID, pins[1].ID)

	ctxAll := fake.UserInProfile(1, "all")
	pins, err = resolver.QuickStartPins(ctxAll)
	require.NoError(t, err)
	require.Len(t, pins, 3)
}

func TestUnpinQuickStart_ownerOnly(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewTagDefinition("project")
	pin := user.QuickStartPin(model.QuickStartPinTag{Key: "project", StringValue: "x"})

	resolver := ResolverForQuickAdd{DB: db.DB}
	ctx := fake.UserInProfile(1, strconv.Itoa(user.Profile.ID))
	_, err := resolver.UnpinQuickStart(fake.User(2), pin.ID)
	require.EqualError(t, err, "pin with id "+strconv.Itoa(pin.ID)+" does not exist")

	unpinned, err := resolver.UnpinQuickStart(ctx, pin.ID)
	require.NoError(t, err)
	assert.Equal(t, pin.ID, unpinned.ID)
	assert.Equal(t, []*gqlmodel.TimeSpanTag{{Key: "project", Value: "x"}}, unpinned.Tags)

	var pinCount, tagCount int
	require.NoError(t, db.Model(new(model.QuickStartPin)).Where("id = ?", pin.ID).Count(&pinCount).Error)
	require.NoError(t, db.Model(new(model.QuickStartPinTag)).Where("quick_start_pin_id = ?", pin.ID).Count(&tagCount).Error)
	assert.Equal(t, 0, pinCount)
	assert.Equal(t, 0, tagCount)
}
