package timespan

import (
	"context"
	"errors"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// TimeSpans returns all time spans for a user
func (r *ResolverForTimeSpan) TimeSpans(ctx context.Context, fromInclusive *model.Time, toInclusive *model.Time, cursor *gqlmodel.InputCursor) (*gqlmodel.PagedTimeSpans, error) {
	user := auth.GetUser(ctx)
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	cursor = normalize(cursor)

	pageSize := *cursor.PageSize
	limit := pageSize
	if pageSize >= 0 {
		limit = pageSize + 1 // read one extra row to detect another page
	}

	if cursor.StartID == nil {
		var s model.TimeSpan
		if err := r.DB.Model(new(model.TimeSpan)).Select("max(id) as id").Find(&s).Error; err != nil {
			return nil, err
		}
		cursor.StartID = &s.ID
	}

	call := r.DB.Preload("Tags").Where("user_id = ?", user.ID).Where("profile_id IN (?)", scope.IDs).Not("end_user_time is NULL").Order("start_user_time DESC").Limit(limit)
	if cursor.Offset != nil && cursor.StartID != nil {
		call = call.Where("id <= ?", *cursor.StartID).Offset(*cursor.Offset)
	}
	if fromInclusive != nil {
		if toInclusive != nil {
			if fromInclusive.Time().After(toInclusive.Time()) {
				return nil, errors.New("fromInclusive must be before toInclusive")
			}

			call = call.Where("start_user_time <= ? AND end_user_time >= ?", toInclusive.OmitTimeZone(), fromInclusive.OmitTimeZone())
		} else {
			call = call.Where("start_user_time >= ? OR end_user_time >= ?", fromInclusive.OmitTimeZone(), fromInclusive.OmitTimeZone())
		}
	} else if toInclusive != nil {
		call = call.Where("end_user_time <= ? OR start_user_time <= ?", toInclusive.OmitTimeZone(), toInclusive.OmitTimeZone())
	}

	var timeSpans []model.TimeSpan
	if err := call.Find(&timeSpans).Error; err != nil {
		return nil, err
	}

	hasMore := pageSize >= 0 && len(timeSpans) > pageSize
	if hasMore {
		timeSpans = timeSpans[:pageSize]
	}

	var result []*gqlmodel.TimeSpan
	for _, span := range timeSpans {
		result = append(result, timeSpanToExternal(span))
	}
	return &gqlmodel.PagedTimeSpans{
		TimeSpans: result,
		Cursor: &gqlmodel.Cursor{
			HasMore:  hasMore,
			Offset:   *cursor.Offset + len(timeSpans),
			StartID:  *cursor.StartID,
			PageSize: *cursor.PageSize},
	}, nil
}

func normalize(cursor *gqlmodel.InputCursor) *gqlmodel.InputCursor {
	if cursor == nil {
		cursor = &gqlmodel.InputCursor{}
	}

	maxPageSize := 100
	if cursor.PageSize == nil || maxPageSize < *cursor.PageSize {
		cursor.PageSize = &maxPageSize
	}

	if cursor.Offset == nil {
		zero := 0
		cursor.Offset = &zero
	}

	return cursor
}
