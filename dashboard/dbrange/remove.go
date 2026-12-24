package dbrange

import (
	"context"
	"errors"
	"strings"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/dashboard/convert"
	"github.com/philosowaffle/traggo/dashboard/util"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// RemoveDashboardRange removes a dashboard range.
func (r *ResolverForRange) RemoveDashboardRange(ctx context.Context, rangeID int) (*gqlmodel.NamedDateRange, error) {
	userID := auth.GetUser(ctx).ID
	dashboardRange, err := util.FindDashboardRange(r.DB, rangeID)
	if err != nil {
		return nil, err
	}

	if _, err := util.FindDashboard(r.DB, userID, dashboardRange.DashboardID); err != nil {
		return nil, err
	}

	entries := []model.DashboardEntry{}
	if err := r.DB.Where(model.DashboardEntry{RangeID: rangeID}).Find(&entries).Error; err != nil {
		return nil, err
	}

	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Title)
	}

	if len(entries) != 0 {
		return nil, errors.New("range is used in entries: " + strings.Join(names, ","))
	}

	remove := r.DB.Delete(&model.DashboardRange{}, rangeID)
	return convert.ToExternalDashboardRange(dashboardRange), remove.Error
}
