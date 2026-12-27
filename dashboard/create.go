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
func (r *ResolverForDashboard) CreateDashboard(ctx context.Context, name string) (*gqlmodel.Dashboard, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	dashboard := model.Dashboard{
		UserID:    userID,
		ProfileID: active.ID,
		Name:      name,
	}

	create := r.DB.Create(&dashboard)
	if create.Error != nil {
		return &gqlmodel.Dashboard{}, create.Error
	}

	return convert.ToExternalDashboard(dashboard)
}
