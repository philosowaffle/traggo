package dashboard

import (
	"context"

	"github.com/philosowaffle/traggo/dashboard/convert"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// Dashboards returns all dashboards.
func (r *ResolverForDashboard) Dashboards(ctx context.Context) ([]*gqlmodel.Dashboard, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}

	dashboards := []model.Dashboard{}

	q := r.DB
	q = q.Preload("Entries")
	q = q.Preload("Entries.TagFilters")
	q = q.Preload("Ranges")
	q = q.Preload("Profiles")

	find := q.Where("user_id = ?", userID).Where("(profile_id IN (?) OR profile_id IS NULL)", scope.IDs).Find(&dashboards)

	if find.Error != nil {
		return nil, find.Error
	}

	return convert.ToExternalDashboards(dashboards)
}
