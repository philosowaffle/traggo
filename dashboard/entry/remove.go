package entry

import (
	"context"

	"github.com/philosowaffle/traggo/dashboard/convert"
	"github.com/philosowaffle/traggo/dashboard/util"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// RemoveDashboardEntry removes a dashboard entry.
func (r *ResolverForEntry) RemoveDashboardEntry(ctx context.Context, id int) (*gqlmodel.DashboardEntry, error) {

	userID := auth.GetUser(ctx).ID

	entry, err := util.FindDashboardEntry(r.DB, id)
	if err != nil {
		return nil, err
	}

	if _, err := util.FindDashboard(r.DB, userID, entry.DashboardID); err != nil {
		return nil, err
	}

	remove := r.DB.Delete(&model.DashboardEntry{}, id)
	if remove.Error != nil {
		return &gqlmodel.DashboardEntry{}, remove.Error
	}

	return convert.ToExternalEntry(entry)
}
