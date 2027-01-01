package timespan

import (
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func Test_Stop_fail_notExisting(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.Create(&model.TagDefinition{Key: "test", UserID: 5, ProfileID: test.IntPtr(1)})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.StopTimeSpan(fake.User(5), 3, test.ModelTime("2019-06-10T18:35:00+02:00"))
	require.Nil(t, timeSpan)
	require.EqualError(t, err, "time span with id 3 does not exist")
	assertTimeSpanCount(t, db, 0)
}

func Test_Stop_fail_noPermission(t *testing.T) {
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
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
	defer db.Close()
	db.Create(&model.TagDefinition{Key: "test", UserID: 5, ProfileID: test.IntPtr(3)})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.StopTimeSpan(fake.User(2), 3, test.ModelTime("2019-06-10T18:35:00+02:00"))
	require.Nil(t, timeSpan)
	require.EqualError(t, err, "time span with id 3 does not exist")
	assertTimeSpanCount(t, db, 1)
}

func Test_Stop_fail_alreadyFinished(t *testing.T) {
	db := test.InMemoryDB(t)
	db.User(2)
	db.User(5)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        2,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T19:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T17:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
	defer db.Close()
	db.Create(&model.TagDefinition{Key: "test", UserID: 5, ProfileID: test.IntPtr(2)})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.StopTimeSpan(fake.User(2), 3, test.ModelTime("2019-06-10T18:35:00+02:00"))
	require.Nil(t, timeSpan)
	require.EqualError(t, err, "timespan with id 3 has already an end date")
	assertTimeSpanCount(t, db, 1)
}

func Test_Stop_crossOffset(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(2)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        2,
		ProfileID:     1,
		StartUserTime: test.Time("2024-01-01T15:00:00Z"),
		StartUTC:      test.Time("2024-01-01T13:00:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.StopTimeSpan(fake.User(2), 3, test.ModelTime("2024-01-01T13:30:00+00:00"))
	require.NoError(t, err)

	expected := &gqlmodel.TimeSpan{
		ID:        3,
		Start:     test.ModelTime("2024-01-01T15:00:00+02:00"),
		End:       test.ModelTimeP("2024-01-01T15:30:00+02:00"),
		Tags:      []*gqlmodel.TimeSpanTag{},
		ProfileID: 1,
	}
	require.Equal(t, expected, timeSpan)

	assertTimeSpanCount(t, db, 1)
	assertTimeSpanExist(t, db, model.TimeSpan{
		ID:            3,
		UserID:        2,
		ProfileID:     1,
		StartUserTime: test.Time("2024-01-01T15:00:00Z"),
		StartUTC:      test.Time("2024-01-01T13:00:00Z"),
		EndUserTime:   test.TimeP("2024-01-01T15:30:00Z"),
		EndUTC:        test.TimeP("2024-01-01T13:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
}

func Test_Stop(t *testing.T) {
	db := test.InMemoryDB(t)
	db.User(2)
	db.User(5)
	db.Create(&model.TimeSpan{
		ID:            3,
		UserID:        2,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
	defer db.Close()
	db.Create(&model.TagDefinition{Key: "test", UserID: 5, ProfileID: test.IntPtr(2)})

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpan, err := resolver.StopTimeSpan(fake.User(2), 3, test.ModelTime("2019-06-10T18:35:00+02:00"))
	require.NoError(t, err)

	expected := &gqlmodel.TimeSpan{
		ID:        3,
		Start:     test.ModelTime("2019-06-10T18:30:00+02:00"),
		End:       test.ModelTimeP("2019-06-10T18:35:00+02:00"),
		Tags:      []*gqlmodel.TimeSpanTag{},
		ProfileID: 1,
	}
	require.Equal(t, expected, timeSpan)

	assertTimeSpanCount(t, db, 1)
	assertTimeSpanExist(t, db, model.TimeSpan{
		ID:            3,
		UserID:        2,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		StartUTC:      test.Time("2019-06-10T16:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:35:00Z"),
		EndUTC:        test.TimeP("2019-06-10T16:35:00Z"),
		OffsetUTC:     7200,
		Tags:          []model.TimeSpanTag{},
	})
}

func TestStopTimeSpan_saveFails_rollsBack(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(2)
	ts := user.RunningTimeSpan("2019-06-10T18:30:00Z")
	ts.Tag("a", "1").Tag("b", "2")

	table := db.NewScope(&model.TimeSpan{}).TableName()
	db.FailWrites(table, "UPDATE")

	resolver := ResolverForTimeSpan{DB: db.DB}
	stopped, err := resolver.StopTimeSpan(fake.User(2), ts.TimeSpan.ID, test.ModelTime("2019-06-10T18:35:00+02:00"))
	require.Nil(t, stopped)
	require.Error(t, err)

	var stored model.TimeSpan
	require.NoError(t, db.First(&stored, ts.TimeSpan.ID).Error)
	require.Nil(t, stored.EndUserTime)
	require.Nil(t, stored.EndUTC)

	var tags []model.TimeSpanTag
	require.NoError(t, db.Where("time_span_id = ?", ts.TimeSpan.ID).Order("key asc").Find(&tags).Error)
	require.Len(t, tags, 2)
	require.Equal(t, "a", tags[0].Key)
	require.Equal(t, "1", tags[0].StringValue)
	require.Equal(t, "b", tags[1].Key)
	require.Equal(t, "2", tags[1].StringValue)
}
