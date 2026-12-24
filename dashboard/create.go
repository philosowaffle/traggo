package dashboard

import (
	"context"

	"github.com/philosowaffle/traggo/dashboard/convert"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// CreateDashboard creates a dashboard.
func (r *ResolverForDashboard) CreateDashboard(ctx context.Context, name string) (*gqlmodel.Dashboard, error) {
	userID := auth.GetUser(ctx).ID
	dashboard := model.Dashboard{
		UserID: userID,
		Name:   name,
	}

	create := r.DB.Create(&dashboard)
	if create.Error != nil {
		return &gqlmodel.Dashboard{}, create.Error
	}

	return convert.ToExternalDashboard(dashboard)
}
