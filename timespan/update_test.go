package timespan

import (
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
)

func Test_Update_withoutEnd(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(3)
	note := "A note"
	db.Create(&model.TimeSpan{
		ID:            1,
		UserID:        3,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
		Note:          note,
	})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(3), 1, test.ModelTime("2019-06-10T19:30:00+02:00"), nil, nil, nil, "")

	require.Nil(t, err)
	expected := &gqlmodel.TimeSpan{
		ID:        1,
		Start:     test.ModelTime("2019-06-10T19:30:00+02:00"),
		OldStart:  test.ModelTimeP("2019-06-10T18:30:00+02:00"),
		Tags:      []*gqlmodel.TimeSpanTag{},
		Note:      "",
		ProfileID: 1,
	}
	require.Equal(t, expected, timeSpan)
	assertTimeSpanCount(t, db, 1)
	assertTimeSpanExist(t, db, model.TimeSpan{
		ID:            1,
		UserID:        3,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T19:30:00Z"),
		StartUTC:      test.Time("2019-06-10T17:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
		Note:          "",
	})
}

func Test_Update(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	note := "A note"
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
		Note:          note,
	})

	note = "An upated note"
	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T20:30:00+02:00"), nil, nil, note)
	log.Debug().Msg("oops")
	require.Nil(t, err)
	expected := &gqlmodel.TimeSpan{
		ID:        3,
		Start:     test.ModelTime("2019-06-10T18:30:00+02:00"),
		OldStart:  test.ModelTimeP("2019-06-10T18:30:00+02:00"),
		End:       test.ModelTimeP("2019-06-10T20:30:00+02:00"),
		Tags:      []*gqlmodel.TimeSpanTag{},
		Note:      note,
		ProfileID: 1,
	}
	require.Equal(t, expected, timeSpan)
	assertTimeSpanCount(t, db, 1)
	assertTimeSpanExist(t, db, model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T20:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T18:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
		Note:          note,
	})
}

func Test_Update_crossOffset(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2024-01-01T14:00:00Z"),
		StartUTC:      test.Time("2024-01-01T12:00:00Z"),
		EndUserTime:   test.TimeP("2024-01-01T14:30:00Z"),
		EndUTC:        test.TimeP("2024-01-01T12:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2024-01-01T15:00:00+02:00"),
		test.ModelTimeP("2024-01-01T13:30:00+00:00"), nil, nil, "")
	require.NoError(t, err)

	expected := &gqlmodel.TimeSpan{
		ID:        3,
		Start:     test.ModelTime("2024-01-01T15:00:00+02:00"),
		OldStart:  test.ModelTimeP("2024-01-01T14:00:00+02:00"),
		End:       test.ModelTimeP("2024-01-01T15:30:00+02:00"),
		Tags:      []*gqlmodel.TimeSpanTag{},
		Note:      "",
		ProfileID: 1,
	}
	require.Equal(t, expected, timeSpan)

	assertTimeSpanCount(t, db, 1)
	assertTimeSpanExist(t, db, model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2024-01-01T15:00:00Z"),
		StartUTC:      test.Time("2024-01-01T13:00:00Z"),
		EndUserTime:   test.TimeP("2024-01-01T15:30:00Z"),
		EndUTC:        test.TimeP("2024-01-01T13:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
		Note:          "",
	})
}

func Test_Update_fail_endBeforeStart(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T16:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T17:30:00+02:00"), nil, nil, "")
	require.Nil(t, timeSpan)
	require.EqualError(t, err, "start must be before end")
	assertTimeSpanCount(t, db, 1)
}

func Test_Update_fail_notExistingTag(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T16:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T18:35:00+02:00"), []*gqlmodel.InputTimeSpanTag{{Key: "test"}}, nil, "nil")
	require.Nil(t, timeSpan)
	require.EqualError(t, err, "tag 'test' does not exist")
	assertTimeSpanCount(t, db, 1)
	assertTimeSpanExist(t, db, model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T16:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
}

func Test_Update_withTag(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T19:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T17:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
	db.Create(&model.TagDefinition{Key: "test", UserID: 5, ProfileID: test.IntPtr(1)})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T19:30:00+02:00"), []*gqlmodel.InputTimeSpanTag{{Key: "test"}}, nil, "")
	require.NotNil(t, timeSpan)
	require.NoError(t, err)
	assertTimeSpanCount(t, db, 1)
	assertTimeSpanExist(t, db, model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T19:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T17:30:00Z"),
		OffsetUTC:     7200,
		Tags: []model.TimeSpanTag{
			{Key: "test", TimeSpanID: 3},
		},
	})
}

func Test_Update_fail_tagAddedMultipleTimes(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T16:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
	db.Create(&model.TagDefinition{Key: "test", UserID: 5, ProfileID: test.IntPtr(1)})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T18:35:00+02:00"), []*gqlmodel.InputTimeSpanTag{{Key: "test"}, {Key: "test"}}, nil, "")
	require.Nil(t, timeSpan)
	require.EqualError(t, err, "tag 'test:' is present multiple times")
	assertTimeSpanCount(t, db, 1)
}

func Test_Update_withMultipleValuesForSameKey(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TagDefinition{Key: "pet", UserID: 5, ProfileID: test.IntPtr(1)})
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T19:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T17:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T19:30:00+02:00"), []*gqlmodel.InputTimeSpanTag{
			{Key: "pet", Value: "a"},
			{Key: "pet", Value: "b"},
		}, nil, "")
	require.NoError(t, err)
	require.Equal(t, []*gqlmodel.TimeSpanTag{
		{Key: "pet", Value: "a"},
		{Key: "pet", Value: "b"},
	}, timeSpan.Tags)

	timeSpan, err = resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T19:30:00+02:00"), []*gqlmodel.InputTimeSpanTag{
			{Key: "pet", Value: "b"},
		}, nil, "")
	require.NoError(t, err)
	require.Equal(t, []*gqlmodel.TimeSpanTag{
		{Key: "pet", Value: "b"},
	}, timeSpan.Tags)
}

func Test_Update_fail_notExisting(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TagDefinition{Key: "test", UserID: 5, ProfileID: test.IntPtr(1)})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T18:35:00+02:00"), []*gqlmodel.InputTimeSpanTag{{Key: "test"}, {Key: "test"}}, nil, "")
	require.Nil(t, timeSpan)
	require.EqualError(t, err, "time span with id 3 does not exist")
	assertTimeSpanCount(t, db, 0)
}

func Test_Update_fail_noPermission(t *testing.T) {
	db := test.InMemoryDB(t)
	db.User(3)
	db.User(2)
	db.User(5)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        3,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T16:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
	defer db.Close()
	db.Create(&model.TagDefinition{Key: "test", UserID: 5, ProfileID: test.IntPtr(1)})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.UpdateTimeSpan(fake.User(2), 3, test.ModelTime("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T18:35:00+02:00"), []*gqlmodel.InputTimeSpanTag{{Key: "test"}, {Key: "test"}}, nil, "")
	require.Nil(t, timeSpan)
	require.EqualError(t, err, "time span with id 3 does not exist")
	assertTimeSpanCount(t, db, 1)
}

func TestUpdateTimeSpan_saveFails_rollsBack(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(5)
	user.NewTagDefinition("a")
	user.NewTagDefinition("b")
	ts := user.TimeSpan("2019-06-10T18:30:00Z", "2019-06-10T19:30:00Z")
	ts.Tag("a", "1").Tag("b", "2")

	table := db.NewScope(&model.TimeSpan{}).TableName()
	db.FailWrites(table, "UPDATE")

	resolver := ResolverForTimeSpan{DB: db.DB}
	updated, err := resolver.UpdateTimeSpan(fake.User(5), ts.TimeSpan.ID,
		test.ModelTime("2019-06-10T20:30:00+02:00"), test.ModelTimeP("2019-06-10T21:30:00+02:00"), nil, nil, "changed")
	require.Nil(t, updated)
	require.Error(t, err)

	var stored model.TimeSpan
	require.NoError(t, db.First(&stored, ts.TimeSpan.ID).Error)
	require.Equal(t, test.Time("2019-06-10T18:30:00Z"), stored.StartUserTime)
	require.Equal(t, test.Time("2019-06-10T19:30:00Z"), *stored.EndUserTime)
	require.Equal(t, "", stored.Note)

	var tags []model.TimeSpanTag
	require.NoError(t, db.Where("time_span_id = ?", ts.TimeSpan.ID).Order("key asc").Find(&tags).Error)
	require.Len(t, tags, 2)
	require.Equal(t, "a", tags[0].Key)
	require.Equal(t, "1", tags[0].StringValue)
	require.Equal(t, "b", tags[1].Key)
	require.Equal(t, "2", tags[1].StringValue)
}

func TestUpdateTimeSpan_lookupError(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.DropTable(db.NewScope(&model.TimeSpan{}).TableName())

	resolver := ResolverForTimeSpan{DB: db.DB}
	updated, err := resolver.UpdateTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:30:00+02:00"), nil, nil, nil, "")
	require.Nil(t, updated)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "does not exist")
}
