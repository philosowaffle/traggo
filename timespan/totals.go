package timespan

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

const maxTotalsRanges = 400

// TimeSpanTotals returns the total seconds of ended time spans overlapping each
// range, clipped to that range. Running timers are excluded and the caller adds
// them client-side so they can tick without server polling.
func (r *ResolverForTimeSpan) TimeSpanTotals(ctx context.Context, ranges []*gqlmodel.Range) ([]*gqlmodel.RangedTotal, error) {
	if len(ranges) < 1 || len(ranges) > maxTotalsRanges {
		return nil, errors.New("ranges must contain between 1 and 400 entries")
	}

	var minStart, maxEnd time.Time
	for i, rg := range ranges {
		if rg == nil {
			return nil, errors.New("range must not be null")
		}
		start := rg.Start.OmitTimeZone()
		end := rg.End.OmitTimeZone()
		if start.After(end) {
			return nil, errors.New("range start must be before range end")
		}
		if i == 0 || start.Before(minStart) {
			minStart = start
		}
		if i == 0 || end.After(maxEnd) {
			maxEnd = end
		}
	}

	user := auth.GetUser(ctx)
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	var spans []model.TimeSpan
	call := r.DB.Model(new(model.TimeSpan)).
		Select("start_user_time, end_user_time").
		Where("user_id = ?", user.ID).
		Where("profile_id IN (?)", scope.IDs).
		Not("end_user_time is NULL").
		Where("start_user_time < ? AND end_user_time > ?", maxEnd, minStart).
		Find(&spans)
	if call.Error != nil {
		return nil, call.Error
	}

	// start_user_time / end_user_time are wall-clock values in the span's single
	// OffsetUTC (ADR 005), so their difference is real elapsed time.
	result := make([]*gqlmodel.RangedTotal, len(ranges))
	for i, rg := range ranges {
		rangeStart := rg.Start.OmitTimeZone()
		rangeEnd := rg.End.OmitTimeZone()
		var total time.Duration
		// O(spans x ranges): the span set is limited to the requested window and
		// the range list is capped at maxTotalsRanges, so this stays small.
		for _, span := range spans {
			start := model.Time(span.StartUserTime).OmitTimeZone()
			end := model.Time(*span.EndUserTime).OmitTimeZone()
			if start.Before(rangeStart) {
				start = rangeStart
			}
			if end.After(rangeEnd) {
				end = rangeEnd
			}
			if end.After(start) {
				total += end.Sub(start)
			}
		}
		result[i] = &gqlmodel.RangedTotal{
			Start:              rg.Start,
			End:                rg.End,
			TimeSpendInSeconds: int(math.Round(total.Seconds())),
		}
	}
	return result, nil
}
