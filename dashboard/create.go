package dashboard

import (
	"context"

	"github.com/philosowaffle/traggo/dashboard/convert"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// CreateDashboard creates a dashboard.
func (r *ResolverForDashboard) CreateDashboard(ctx context.Context, name string, in *gqlmodel.InputDashboardScope) (*gqlmodel.Dashboard, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}

	var spec dashboardScopeSpec
	if in == nil {
		active, err := scope.RequireSingle()
		if err != nil {
			return nil, err
		}
		id := active.ID
		spec = dashboardScopeSpec{profileID: &id}
	} else {
		spec, err = resolveDashboardScope(r.DB, userID, scope.Single, in)
		if err != nil {
			return nil, err
		}
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.Dashboard, error) {
		tx.Rollback()
		return nil, err
	}

	dashboard := model.Dashboard{
		UserID:      userID,
		Name:        name,
		ProfileID:   spec.profileID,
		GlobalScope: spec.globalScope,
	}
	if err := tx.Create(&dashboard).Error; err != nil {
		return fail(err)
	}
	if err := applyDashboardScopeRows(tx, dashboard.ID, spec); err != nil {
		return fail(err)
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	applyScopeToDashboard(&dashboard, spec)
	return convert.ToExternalDashboard(dashboard)
}
