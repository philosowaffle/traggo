package dashboard

import (
	"errors"
	"fmt"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

type dashboardScopeSpec struct {
	profileID   *int
	globalScope string
	profileIDs  []int
}

func resolveDashboardScope(db *gorm.DB, userID int, active *model.Profile, in *gqlmodel.InputDashboardScope) (dashboardScopeSpec, error) {
	switch in.Scope {
	case gqlmodel.DashboardScopeProfile:
		var profileID int
		switch {
		case in.ProfileID != nil:
			profileID = *in.ProfileID
		case active != nil:
			profileID = active.ID
		default:
			return dashboardScopeSpec{}, errors.New("choose which profile this dashboard belongs to")
		}
		var p model.Profile
		find := db.Where("id = ? AND user_id = ?", profileID, userID).Find(&p)
		if find.RecordNotFound() {
			return dashboardScopeSpec{}, fmt.Errorf("profile with id %d does not exist", profileID)
		}
		if find.Error != nil {
			return dashboardScopeSpec{}, find.Error
		}
		id := profileID
		return dashboardScopeSpec{profileID: &id}, nil
	case gqlmodel.DashboardScopeAllProfiles:
		return dashboardScopeSpec{globalScope: model.DashboardScopeAll}, nil
	case gqlmodel.DashboardScopeChosenProfiles:
		ids := make([]int, 0, len(in.ProfileIds))
		seen := make(map[int]bool, len(in.ProfileIds))
		for _, id := range in.ProfileIds {
			if seen[id] {
				continue
			}
			seen[id] = true
			var p model.Profile
			find := db.Where("id = ? AND user_id = ?", id, userID).Find(&p)
			if find.RecordNotFound() {
				return dashboardScopeSpec{}, fmt.Errorf("profile with id %d does not exist", id)
			}
			if find.Error != nil {
				return dashboardScopeSpec{}, find.Error
			}
			ids = append(ids, id)
		}
		if len(ids) == 0 {
			return dashboardScopeSpec{}, errors.New("choose at least one profile")
		}
		return dashboardScopeSpec{globalScope: model.DashboardScopeChosen, profileIDs: ids}, nil
	default:
		return dashboardScopeSpec{}, errors.New("invalid dashboard scope")
	}
}

func applyDashboardScopeRows(tx *gorm.DB, dashboardID int, spec dashboardScopeSpec) error {
	if err := tx.Where("dashboard_id = ?", dashboardID).Delete(new(model.DashboardProfile)).Error; err != nil {
		return err
	}
	if spec.globalScope == model.DashboardScopeChosen {
		for _, profileID := range spec.profileIDs {
			row := model.DashboardProfile{DashboardID: dashboardID, ProfileID: profileID}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func applyScopeToDashboard(dashboard *model.Dashboard, spec dashboardScopeSpec) {
	dashboard.ProfileID = spec.profileID
	dashboard.GlobalScope = spec.globalScope
	dashboard.Profiles = nil
	if spec.globalScope == model.DashboardScopeChosen {
		for _, profileID := range spec.profileIDs {
			dashboard.Profiles = append(dashboard.Profiles, model.DashboardProfile{
				DashboardID: dashboard.ID,
				ProfileID:   profileID,
			})
		}
	}
}
