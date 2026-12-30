package timespan

import (
	"fmt"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/philosowaffle/traggo/test/fake"
	"github.com/stretchr/testify/require"
)

func totalsSpan(id, userID int, start, end string, tags ...model.TimeSpanTag) *model.TimeSpan {
	return &model.TimeSpan{
		ID:            id,
		UserID:        userID,
		ProfileID:     1,
		StartUserTime: test.Time(start),
		EndUserTime:   test.TimeP(end),
		StartUTC:      test.Time(start),
		EndUTC:        test.TimeP(end),
		Tags:          tags,
	}
}

func totalsRunningSpan(id, userID int, start string) *model.TimeSpan {
	return &model.TimeSpan{
		ID:            id,
		UserID:        userID,
		ProfileID:     1,
		StartUserTime: test.Time(start),
		StartUTC:      test.Time(start),
	}
}

func totalsOffsetSpan(id, userID int, start, end string, tags ...model.TimeSpanTag) *model.TimeSpan {
	startTime := test.ModelTime(start)
	endTime := test.ModelTime(end)
	_, offset := startTime.Time().Zone()
	span := &model.TimeSpan{
		ID:            id,
		UserID:        userID,
		ProfileID:     1,
		StartUTC:      startTime.UTC(),
		StartUserTime: model.UserWallClock(startTime.Time(), offset),
		OffsetUTC:     offset,
		Tags:          tags,
	}
	span.SetEnd(endTime.Time())
	return span
}

func totalRange(start, end string) *gqlmodel.Range {
	return &gqlmodel.Range{
		Start: test.ModelTime(start),
		End:   test.ModelTime(end),
	}
}

func TestTimeSpanTotals(t *testing.T) {
	d := []struct {
		name     string
		spans    []*model.TimeSpan
		ranges   []*gqlmodel.Range
		expected []int
	}{
		{
			name:     "span inside range",
			spans:    []*model.TimeSpan{totalsSpan(1, 5, "2019-06-10T10:00:00Z", "2019-06-10T10:30:00Z")},
			ranges:   []*gqlmodel.Range{totalRange("2019-06-10T09:00:00Z", "2019-06-10T11:00:00Z")},
			expected: []int{1800},
		},
		{
			name:  "span crossing midnight split across day ranges",
			spans: []*model.TimeSpan{totalsSpan(1, 5, "2019-06-10T23:00:00Z", "2019-06-11T01:00:00Z")},
			ranges: []*gqlmodel.Range{
				totalRange("2019-06-10T00:00:00Z", "2019-06-11T00:00:00Z"),
				totalRange("2019-06-11T00:00:00Z", "2019-06-12T00:00:00Z"),
			},
			expected: []int{3600, 3600},
		},
		{
			name:     "span covering whole range",
			spans:    []*model.TimeSpan{totalsSpan(1, 5, "2019-06-10T08:00:00Z", "2019-06-10T12:00:00Z")},
			ranges:   []*gqlmodel.Range{totalRange("2019-06-10T09:00:00Z", "2019-06-10T10:00:00Z")},
			expected: []int{3600},
		},
		{
			name:     "span touching range boundary counts zero",
			spans:    []*model.TimeSpan{totalsSpan(1, 5, "2019-06-10T10:00:00Z", "2019-06-10T11:00:00Z")},
			ranges:   []*gqlmodel.Range{totalRange("2019-06-10T11:00:00Z", "2019-06-10T12:00:00Z")},
			expected: []int{0},
		},
		{
			name: "overlapping spans summed as-is",
			spans: []*model.TimeSpan{
				totalsSpan(1, 5, "2019-06-10T10:00:00Z", "2019-06-10T11:00:00Z"),
				totalsSpan(2, 5, "2019-06-10T10:30:00Z", "2019-06-10T11:30:00Z"),
			},
			ranges:   []*gqlmodel.Range{totalRange("2019-06-10T10:00:00Z", "2019-06-10T12:00:00Z")},
			expected: []int{7200},
		},
		{
			name: "running timer excluded",
			spans: []*model.TimeSpan{
				totalsSpan(1, 5, "2019-06-10T10:00:00Z", "2019-06-10T10:15:00Z"),
				totalsRunningSpan(2, 5, "2019-06-10T10:00:00Z"),
			},
			ranges:   []*gqlmodel.Range{totalRange("2019-06-10T09:00:00Z", "2019-06-10T11:00:00Z")},
			expected: []int{900},
		},
		{
			name: "another user's spans excluded",
			spans: []*model.TimeSpan{
				totalsSpan(1, 5, "2019-06-10T10:00:00Z", "2019-06-10T11:00:00Z"),
				totalsSpan(2, 2, "2019-06-10T10:00:00Z", "2019-06-10T11:00:00Z"),
			},
			ranges:   []*gqlmodel.Range{totalRange("2019-06-10T09:00:00Z", "2019-06-10T12:00:00Z")},
			expected: []int{3600},
		},
		{
			name:     "untagged span counted",
			spans:    []*model.TimeSpan{totalsSpan(1, 5, "2019-06-10T10:00:00Z", "2019-06-10T11:00:00Z")},
			ranges:   []*gqlmodel.Range{totalRange("2019-06-10T09:00:00Z", "2019-06-10T12:00:00Z")},
			expected: []int{3600},
		},
		{
			name: "multi-tag span counted once",
			spans: []*model.TimeSpan{
				totalsSpan(1, 5, "2019-06-10T10:00:00Z", "2019-06-10T11:00:00Z",
					model.TimeSpanTag{Key: "a", StringValue: "1"},
					model.TimeSpanTag{Key: "b", StringValue: "2"},
				),
			},
			ranges:   []*gqlmodel.Range{totalRange("2019-06-10T09:00:00Z", "2019-06-10T12:00:00Z")},
			expected: []int{3600},
		},
		{
			name:  "range with timezone offset compared by wall clock",
			spans: []*model.TimeSpan{totalsSpan(1, 5, "2019-06-10T20:00:00Z", "2019-06-10T21:00:00Z")},
			ranges: []*gqlmodel.Range{
				totalRange("2019-06-10T20:00:00+02:00", "2019-06-10T21:00:00+02:00"),
			},
			expected: []int{3600},
		},
		{
			name:     "cross-offset span uses real elapsed duration",
			spans:    []*model.TimeSpan{totalsOffsetSpan(1, 5, "2024-01-01T15:00:00+02:00", "2024-01-01T13:30:00+00:00")},
			ranges:   []*gqlmodel.Range{totalRange("2024-01-01T00:00:00+02:00", "2024-01-02T00:00:00+02:00")},
			expected: []int{1800},
		},
		{
			name:     "DST fall-back span uses real elapsed duration",
			spans:    []*model.TimeSpan{totalsOffsetSpan(1, 5, "2024-10-27T02:30:00+02:00", "2024-10-27T02:10:00+01:00")},
			ranges:   []*gqlmodel.Range{totalRange("2024-10-27T00:00:00+02:00", "2024-10-28T00:00:00+02:00")},
			expected: []int{2400},
		},
		{
			name:  "result order matches input order",
			spans: []*model.TimeSpan{totalsSpan(1, 5, "2019-06-10T10:00:00Z", "2019-06-10T11:00:00Z")},
			ranges: []*gqlmodel.Range{
				totalRange("2019-06-11T00:00:00Z", "2019-06-12T00:00:00Z"),
				totalRange("2019-06-10T00:00:00Z", "2019-06-11T00:00:00Z"),
			},
			expected: []int{0, 3600},
		},
	}

	for _, testData := range d {
		t.Run(fmt.Sprintf("%s", testData.name), func(t *testing.T) {
			db := test.InMemoryDB(t)
			db.User(5)
			db.User(2)
			defer db.Close()
			for _, entry := range testData.spans {
				db.Create(entry)
			}

			resolver := ResolverForTimeSpan{DB: db.DB}
			totals, err := resolver.TimeSpanTotals(fake.User(5), testData.ranges)

			require.NoError(t, err)
			require.Len(t, totals, len(testData.expected))
			for i, rg := range testData.ranges {
				require.Equal(t, testData.expected[i], totals[i].TimeSpendInSeconds)
				require.Equal(t, rg.Start, totals[i].Start)
				require.Equal(t, rg.End, totals[i].End)
			}
		})
	}
}

func TestTimeSpanTotals_fail(t *testing.T) {
	tooMany := make([]*gqlmodel.Range, maxTotalsRanges+1)
	for i := range tooMany {
		tooMany[i] = totalRange("2019-06-10T00:00:00Z", "2019-06-11T00:00:00Z")
	}

	d := []struct {
		name   string
		ranges []*gqlmodel.Range
		err    string
	}{
		{
			name:   "empty ranges",
			ranges: []*gqlmodel.Range{},
			err:    "ranges must contain between 1 and 400 entries",
		},
		{
			name:   "too many ranges",
			ranges: tooMany,
			err:    "ranges must contain between 1 and 400 entries",
		},
		{
			name: "start after end",
			ranges: []*gqlmodel.Range{
				totalRange("2019-06-11T00:00:00Z", "2019-06-10T00:00:00Z"),
			},
			err: "range start must be before range end",
		},
	}

	for _, testData := range d {
		t.Run(testData.name, func(t *testing.T) {
			db := test.InMemoryDB(t)
			db.User(5)
			defer db.Close()

			resolver := ResolverForTimeSpan{DB: db.DB}
			totals, err := resolver.TimeSpanTotals(fake.User(5), testData.ranges)

			require.Nil(t, totals)
			require.EqualError(t, err, testData.err)
		})
	}
}
