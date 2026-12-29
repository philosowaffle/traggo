package dashboard

import (
	"context"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/dashboard/convert"

	"github.com/philosowaffle/traggo/dashboard/util"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// UpdateDashboard updates a dashboard.
func (r *ResolverForDashboard) UpdateDashboard(ctx context.Context, id int, name string, in *gqlmodel.InputDashboardScope) (*gqlmodel.Dashboard, error) {
	userID := auth.GetUser(ctx).ID

	if _, err := util.FindDashboard(r.DB, userID, id); err != nil {
		return nil, err
	}

	var spec *dashboardScopeSpec
	if in != nil {
		scope, err := profile.Resolve(ctx, r.DB)
		if err != nil {
			return nil, err
		}
		resolved, err := resolveDashboardScope(r.DB, userID, scope.Single, in)
		if err != nil {
			return nil, err
		}
		spec = &resolved
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.Dashboard, error) {
		tx.Rollback()
		return nil, err
	}

	updates := map[string]interface{}{"name": name}
	if spec != nil {
		updates["global_scope"] = spec.globalScope
		if spec.profileID != nil {
			updates["profile_id"] = *spec.profileID
		} else {
			updates["profile_id"] = gorm.Expr("NULL")
		}
	}
	if err := tx.Model(new(model.Dashboard)).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(updates).Error; err != nil {
		return fail(err)
	}
	if spec != nil {
		if err := applyDashboardScopeRows(tx, id, *spec); err != nil {
			return fail(err)
		}
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	updated := model.Dashboard{}
	query := r.DB.Preload("Entries").
		Preload("Entries.TagFilters").
		Preload("Ranges").
		Preload("Profiles").
		Where("id = ? AND user_id = ?", id, userID)
	if err := query.Find(&updated).Error; err != nil {
		return nil, err
	}
	return convert.ToExternalDashboard(updated)
}
