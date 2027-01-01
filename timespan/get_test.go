package timespan

import (
	"fmt"
	"testing"
	"time"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

var (
	timeSpan1 = &model.TimeSpan{
		ID:            1,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:40:00Z"),
		StartUTC:      test.Time("2019-06-10T18:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T18:40:00Z"),
		OffsetUTC:     0,
		Tags: []model.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
	}
	modelTimeSpan1 = gqlmodel.TimeSpan{
		ID:    1,
		Start: test.ModelTime("2019-06-10T18:30:00Z"),
		End:   test.ModelTimeP("2019-06-10T18:40:00Z"),
		Tags: []*gqlmodel.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
		ProfileID: 1,
	}
	timeSpan2 = &model.TimeSpan{
		ID:            2,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:40:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:50:00Z"),
		StartUTC:      test.Time("2019-06-10T18:40:00Z"),
		EndUTC:        test.TimeP("2019-06-10T18:50:00Z"),
		OffsetUTC:     0,
		Tags: []model.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
	}
	modelTimeSpan2 = gqlmodel.TimeSpan{
		ID:    2,
		Start: test.ModelTime("2019-06-10T18:40:00Z"),
		End:   test.ModelTimeP("2019-06-10T18:50:00Z"),
		Tags: []*gqlmodel.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
		ProfileID: 1,
	}
	timeSpan3 = &model.TimeSpan{
		ID:            3,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:50:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T19:00:00Z"),
		StartUTC:      test.Time("2019-06-10T18:50:00Z"),
		EndUTC:        test.TimeP("2019-06-10T19:00:00Z"),
		OffsetUTC:     0,
		Tags: []model.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
	}
	modelTimeSpan3 = gqlmodel.TimeSpan{
		ID:    3,
		Start: test.ModelTime("2019-06-10T18:50:00Z"),
		End:   test.ModelTimeP("2019-06-10T19:00:00Z"),
		Tags: []*gqlmodel.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
		ProfileID: 1,
	}
	timeSpan4 = &model.TimeSpan{
		ID:            4,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-10T18:00:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T19:00:00Z"),
		StartUTC:      test.Time("2019-06-10T18:00:00Z"),
		EndUTC:        test.TimeP("2019-06-10T19:00:00Z"),
		OffsetUTC:     0,
		Tags: []model.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
	}
	modelTimeSpan4 = gqlmodel.TimeSpan{
		ID:    4,
		Start: test.ModelTime("2019-06-10T18:00:00Z"),
		End:   test.ModelTimeP("2019-06-10T19:00:00Z"),
		Tags: []*gqlmodel.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
		ProfileID: 1,
	}
	runningTimeSpan = &model.TimeSpan{
		ID:            5,
		UserID:        5,
		ProfileID:     1,
		StartUserTime: test.Time("2019-06-11T18:00:00Z"),
		StartUTC:      test.Time("2019-06-11T18:00:00Z"),
		EndUserTime:   nil,
		EndUTC:        nil,
		OffsetUTC:     0,
		Tags: []model.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
	}
	modelRunningTimeSpan = gqlmodel.TimeSpan{
		ID:    5,
		Start: test.ModelTime("2019-06-11T18:00:00Z"),
		End:   nil,
		Tags: []*gqlmodel.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
		ProfileID: 1,
	}
	timeSpanOtherUser = &model.TimeSpan{
		ID:            6,
		UserID:        2,
		ProfileID:     2,
		StartUserTime: test.Time("2019-06-10T18:30:00Z"),
		EndUserTime:   test.TimeP("2019-06-10T18:40:00Z"),
		StartUTC:      test.Time("2019-06-10T18:30:00Z"),
		EndUTC:        test.TimeP("2019-06-10T18:40:00Z"),
		OffsetUTC:     0,
		Tags: []model.TimeSpanTag{
			{Key: "test"},
			{Key: "test2"},
		},
	}
)

type data struct {
	DB       []*model.TimeSpan
	From     *model.Time
	To       *model.Time
	Expected []*gqlmodel.TimeSpan
	Cursor   *gqlmodel.InputCursor
}

func (d data) String() string {
	str := "DB=["
	for _, v := range d.DB {
		str += fmt.Sprint(v.ID) + ","
	}
	str = str + "]"
	if d.From != nil {
		str = str + "|From=" + d.From.Time().Format(time.RFC3339)
	}
	if d.To != nil {
		str = str + "|To=" + d.To.Time().Format(time.RFC3339)
	}

	str += "|Expected=["
	for _, v := range d.Expected {
		str += fmt.Sprint(v.ID) + ","
	}
	str = str + "]"
	return str
}

func TestGet(t *testing.T) {
	d := []data{
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpanOtherUser},
			From:     nil,
			To:       nil,
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan1},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4, runningTimeSpan},
			From:     nil,
			To:       nil,
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan3, &modelTimeSpan2, &modelTimeSpan1, &modelTimeSpan4},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4},
			From:     nil,
			To:       nil,
			Cursor:   &gqlmodel.InputCursor{PageSize: p(1)},
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan3},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4},
			From:     nil,
			To:       nil,
			Cursor:   &gqlmodel.InputCursor{PageSize: p(1), Offset: p(1), StartID: p(4)},
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan2},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4},
			From:     nil,
			To:       nil,
			Cursor:   &gqlmodel.InputCursor{PageSize: p(1), Offset: p(0), StartID: p(1)},
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan1},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4},
			From:     test.ModelTimeP("2019-06-10T18:40:01+02:00"),
			To:       nil,
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan3, &modelTimeSpan2, &modelTimeSpan4},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4},
			From:     modelTimeSpan1.End,
			To:       nil,
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan3, &modelTimeSpan2, &modelTimeSpan1, &modelTimeSpan4},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4},
			From:     nil,
			To:       test.ModelTimeP("2019-06-10T18:45:00+02:00"),
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan2, &modelTimeSpan1, &modelTimeSpan4},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4},
			From:     test.ModelTimeP("2019-06-10T18:35:00+02:00"),
			To:       test.ModelTimeP("2019-06-10T18:45:00+02:00"),
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan2, &modelTimeSpan1, &modelTimeSpan4},
		},
		{
			DB:       []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4},
			From:     test.ModelTimeP("2019-06-10T18:55:00+02:00"),
			To:       test.ModelTimeP("2019-06-10T18:56:00+02:00"),
			Expected: []*gqlmodel.TimeSpan{&modelTimeSpan3, &modelTimeSpan4},
		},
		{
			DB:       []*model.TimeSpan{runningTimeSpan},
			From:     test.ModelTimeP("2019-06-11T18:30:00Z"),
			To:       test.ModelTimeP("2019-06-11T19:00:00Z"),
			Expected: nil,
		},
	}

	for i, testData := range d {
		t.Run(fmt.Sprintf("%d>%s", i, testData), func(t *testing.T) {
			db := test.InMemoryDB(t)
			db.User(5)
			db.User(2)
			defer db.Close()
			for _, entry := range testData.DB {
				db.Create(entry)
			}

			resolver := ResolverForTimeSpan{DB: db.DB}
			timeSpans, err := resolver.TimeSpans(fake.User(5), testData.From, testData.To, testData.Cursor)

			require.NoError(t, err)
			require.Equal(t, testData.Expected, timeSpans.TimeSpans)
		})
	}
}

func TestGet_cursor(t *testing.T) {
	allSpans := []*model.TimeSpan{timeSpan1, timeSpan2, timeSpan3, timeSpan4}
	d := []struct {
		name           string
		DB             []*model.TimeSpan
		Cursor         *gqlmodel.InputCursor
		Expected       []*gqlmodel.TimeSpan
		ExpectedCursor *gqlmodel.Cursor
	}{
		{
			name:           "empty result",
			DB:             []*model.TimeSpan{timeSpanOtherUser},
			Cursor:         nil,
			Expected:       nil,
			ExpectedCursor: &gqlmodel.Cursor{HasMore: false, Offset: 0, StartID: 6, PageSize: 100},
		},
		{
			name:           "short page",
			DB:             allSpans,
			Cursor:         &gqlmodel.InputCursor{PageSize: p(10)},
			Expected:       []*gqlmodel.TimeSpan{&modelTimeSpan3, &modelTimeSpan2, &modelTimeSpan1, &modelTimeSpan4},
			ExpectedCursor: &gqlmodel.Cursor{HasMore: false, Offset: 4, StartID: 4, PageSize: 10},
		},
		{
			name:           "exact-multiple last page",
			DB:             allSpans,
			Cursor:         &gqlmodel.InputCursor{PageSize: p(2), Offset: p(2), StartID: p(4)},
			Expected:       []*gqlmodel.TimeSpan{&modelTimeSpan1, &modelTimeSpan4},
			ExpectedCursor: &gqlmodel.Cursor{HasMore: false, Offset: 4, StartID: 4, PageSize: 2},
		},
		{
			name:           "exact single full page",
			DB:             allSpans,
			Cursor:         &gqlmodel.InputCursor{PageSize: p(4)},
			Expected:       []*gqlmodel.TimeSpan{&modelTimeSpan3, &modelTimeSpan2, &modelTimeSpan1, &modelTimeSpan4},
			ExpectedCursor: &gqlmodel.Cursor{HasMore: false, Offset: 4, StartID: 4, PageSize: 4},
		},
		{
			name:           "full page with more after",
			DB:             allSpans,
			Cursor:         &gqlmodel.InputCursor{PageSize: p(2)},
			Expected:       []*gqlmodel.TimeSpan{&modelTimeSpan3, &modelTimeSpan2},
			ExpectedCursor: &gqlmodel.Cursor{HasMore: true, Offset: 2, StartID: 4, PageSize: 2},
		},
		{
			name:           "short last page at non-zero offset",
			DB:             allSpans,
			Cursor:         &gqlmodel.InputCursor{PageSize: p(3), Offset: p(3), StartID: p(4)},
			Expected:       []*gqlmodel.TimeSpan{&modelTimeSpan4},
			ExpectedCursor: &gqlmodel.Cursor{HasMore: false, Offset: 4, StartID: 4, PageSize: 3},
		},
		{
			name:           "unaligned offset with more after",
			DB:             allSpans,
			Cursor:         &gqlmodel.InputCursor{PageSize: p(1), Offset: p(1), StartID: p(4)},
			Expected:       []*gqlmodel.TimeSpan{&modelTimeSpan2},
			ExpectedCursor: &gqlmodel.Cursor{HasMore: true, Offset: 2, StartID: 4, PageSize: 1},
		},
	}

	for _, testData := range d {
		t.Run(testData.name, func(t *testing.T) {
			db := test.InMemoryDB(t)
			db.User(5)
			db.User(2)
			defer db.Close()
			for _, entry := range testData.DB {
				db.Create(entry)
			}

			resolver := ResolverForTimeSpan{DB: db.DB}
			timeSpans, err := resolver.TimeSpans(fake.User(5), nil, nil, testData.Cursor)

			require.NoError(t, err)
			require.Equal(t, testData.Expected, timeSpans.TimeSpans)
			require.Equal(t, testData.ExpectedCursor, timeSpans.Cursor)
		})
	}
}

func TestGet_fail_toBeforeStart(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)

	resolver := ResolverForTimeSpan{DB: db.DB}
	timeSpans, err := resolver.TimeSpans(fake.User(5), test.ModelTimeP("2019-06-10T18:30:00+02:00"),
		test.ModelTimeP("2019-06-10T17:30:00+02:00"), nil)
	require.Nil(t, timeSpans)
	require.EqualError(t, err, "fromInclusive must be before toInclusive")
}

func p(i int) *int {
	return &i
}

func TestTimeSpans_readError(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(5)
	db.DropTable(db.NewScope(&model.TimeSpan{}).TableName())

	resolver := ResolverForTimeSpan{DB: db.DB}
	// StartID skips the initial max(id) query so the failure happens in the page query.
	result, err := resolver.TimeSpans(fake.User(5), nil, nil, &gqlmodel.InputCursor{StartID: test.IntPtr(1)})
	require.Nil(t, result)
	require.Error(t, err)
}
