package timespan

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// CreateTimeSpan creates a time span
func (r *ResolverForTimeSpan) CreateTimeSpan(ctx context.Context, start model.Time, end *model.Time, tags []*gqlmodel.InputTimeSpanTag, note string) (*gqlmodel.TimeSpan, error) {
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	timeSpan, err := timespanToInternal(auth.GetUser(ctx).ID, active.ID, start, end, tags, note)
	if err != nil {
		return nil, err
	}

	if err := TagsExist(r.DB, active.ID, timeSpan.Tags); err != nil {
		return nil, err
	}

	if err := r.DB.Create(&timeSpan).Error; err != nil {
		return nil, err
	}

	external := timeSpanToExternal(timeSpan)
	return external, nil
}
