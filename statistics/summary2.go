package statistics

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	dashboardutil "github.com/philosowaffle/traggo/dashboard/util"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/setting"
	"github.com/philosowaffle/traggo/time"
)

// Stats2 another version of the stats endpoint
func (r *ResolverForStatistics) Stats2(ctx context.Context, now model.Time, stats gqlmodel.InputStatsSelection, dashboardID *int) ([]*gqlmodel.RangedStatisticsEntries, error) {

	settings, err := setting.Get(ctx, r.DB)
	if err != nil {
		return nil, err
	}

	var ranges []*gqlmodel.Range

	staticRanges, err := time.ParseRange(now.OmitTimeZone(),
		time.RelativeRange{From: stats.Range.From, To: stats.Range.To},
		time.InternalInterval(stats.Interval),
		settings.FirstDayOfTheWeekTimeWeekday(),
		settings.LastDayOfTheWeekTimeWeekday())
	if err != nil {
		return nil, err
	}
	for _, r := range staticRanges {
		ranges = append(ranges, &gqlmodel.Range{Start: model.Time(r.From), End: model.Time(r.To)})
	}

	if dashboardID != nil {
		userID := auth.GetUser(ctx).ID
		dashboard, err := dashboardutil.FindDashboard(r.DB, userID, *dashboardID)
		if err != nil {
			return nil, err
		}
		profileIDs, err := r.profileIDsForDashboard(userID, dashboard)
		if err != nil {
			return nil, err
		}
		return r.statsForProfiles(ctx, profileIDs, ranges, stats.Tags, stats.ExcludeTags, stats.IncludeTags)
	}

	return r.Stats(ctx, ranges, stats.Tags, stats.ExcludeTags, stats.IncludeTags)
}

func (r *ResolverForStatistics) profileIDsForDashboard(userID int, dashboard model.Dashboard) ([]int, error) {
	if dashboard.ProfileID != nil {
		return []int{*dashboard.ProfileID}, nil
	}
	if dashboard.GlobalScope == model.DashboardScopeAll {
		var profiles []model.Profile
		if err := r.DB.Where("user_id = ?", userID).Order("id asc").Find(&profiles).Error; err != nil {
			return nil, err
		}
		ids := make([]int, 0, len(profiles))
		for _, p := range profiles {
			ids = append(ids, p.ID)
		}
		return ids, nil
	}
	var scopeProfiles []model.DashboardProfile
	if err := r.DB.Where("dashboard_id = ?", dashboard.ID).Find(&scopeProfiles).Error; err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(scopeProfiles))
	for _, p := range scopeProfiles {
		ids = append(ids, p.ProfileID)
	}
	return ids, nil
}
