package convert

import (
	"sort"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// ToExternalDashboards converts dashboards.
func ToExternalDashboards(dashboards []model.Dashboard) ([]*gqlmodel.Dashboard, error) {
	result := []*gqlmodel.Dashboard{}
	for _, dashboard := range dashboards {
		if converted, err := ToExternalDashboard(dashboard); err == nil {
			result = append(result, converted)
		} else {
			return nil, err
		}
	}
	return result, nil
}

// ToExternalDashboard converts a dashboard.
func ToExternalDashboard(dashboard model.Dashboard) (*gqlmodel.Dashboard, error) {
	entries, err := toExternalEntries(dashboard.Entries)
	if err != nil {
		return nil, err
	}
	ranges, err := toExternalDashboardsRanges(dashboard.Ranges)
	if err != nil {
		return nil, err
	}
	scope := gqlmodel.DashboardScopeProfile
	scopeProfileIds := []int{}
	if dashboard.ProfileID == nil {
		if dashboard.GlobalScope == model.DashboardScopeChosen {
			scope = gqlmodel.DashboardScopeChosenProfiles
			for _, p := range dashboard.Profiles {
				scopeProfileIds = append(scopeProfileIds, p.ProfileID)
			}
			sort.Ints(scopeProfileIds)
		} else {
			scope = gqlmodel.DashboardScopeAllProfiles
		}
	}
	return &gqlmodel.Dashboard{
		ID:              dashboard.ID,
		Name:            dashboard.Name,
		Items:           entries,
		Ranges:          ranges,
		ProfileID:       dashboard.ProfileID,
		Scope:           scope,
		ScopeProfileIds: scopeProfileIds,
	}, nil
}
