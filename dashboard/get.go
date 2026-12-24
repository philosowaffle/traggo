package dashboard

import (
	"context"

	"github.com/philosowaffle/traggo/dashboard/convert"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// Dashboards returns all dashboards.
func (r *ResolverForDashboard) Dashboards(ctx context.Context) ([]*gqlmodel.Dashboard, error) {
	userID := auth.GetUser(ctx).ID

	dashboards := []model.Dashboard{}

	q := r.DB
	q = q.Preload("Entries")
	q = q.Preload("Entries.TagFilters")
	q = q.Preload("Ranges")

	find := q.Where(&model.Dashboard{UserID: userID}).Find(&dashboards)

	if find.Error != nil {
		return nil, find.Error
	}

	return convert.ToExternalDashboards(dashboards)
}
