package graphql

import (
	"context"

	"github.com/philosowaffle/traggo/dashboard"
	"github.com/philosowaffle/traggo/setting"

	"github.com/jinzhu/copier"
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/device"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/generated/gqlschema"
	"github.com/philosowaffle/traggo/merge"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
	"github.com/philosowaffle/traggo/quickadd"
	"github.com/philosowaffle/traggo/statistics"
	"github.com/philosowaffle/traggo/tag"
	"github.com/philosowaffle/traggo/timespan"
	"github.com/philosowaffle/traggo/user"
)

// NewResolver combines all resolvers to a resolver root.
func NewResolver(db *gorm.DB, passStrength int, version model.Version, loginLimiter *device.LoginLimiter, opts ...Option) gqlschema.ResolverRoot {
	r := &resolver{
		ResolverForUser: user.ResolverForUser{
			DB:           db,
			PassStrength: passStrength,
		},
		ResolverForTag: tag.ResolverForTag{
			DB: db,
		},
		ResolverForDevice: device.ResolverForDevice{
			DB:           db,
			LoginLimiter: loginLimiter,
		},
		ResolverForTimeSpan: timespan.ResolverForTimeSpan{
			DB: db,
		},
		ResolverForStatistics: statistics.ResolverForStatistics{
			DB: db,
		},
		ResolverForSettings: setting.ResolverForSettings{
			DB: db,
		},
		ResolverForDashboard: dashboard.NewResolverForDashboard(db),
		ResolverForQuickAdd:  quickadd.ResolverForQuickAdd{DB: db},
		ResolverForProfile:   profile.ResolverForProfile{DB: db},
		ResolverForMerge: merge.ResolverForMerge{
			DB:           db,
			LoginLimiter: loginLimiter,
		},
		version: version,
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Option configures the resolver.
type Option func(*resolver)

// WithPasswordLoginDisabled rejects the username/password login.
func WithPasswordLoginDisabled() Option {
	return func(r *resolver) {
		r.ResolverForDevice.PasswordLoginDisabled = true
		r.ResolverForMerge.PasswordLoginDisabled = true
	}
}

type resolver struct {
	user.ResolverForUser
	tag.ResolverForTag
	device.ResolverForDevice
	timespan.ResolverForTimeSpan
	statistics.ResolverForStatistics
	version model.Version
	setting.ResolverForSettings
	dashboard.ResolverForDashboard
	quickadd.ResolverForQuickAdd
	profile.ResolverForProfile
	merge.ResolverForMerge
}

func (r *resolver) RootMutation() gqlschema.RootMutationResolver {
	return r
}

func (r *resolver) RootQuery() gqlschema.RootQueryResolver {
	return r
}

func (r *resolver) Version(ctx context.Context) (*gqlmodel.Version, error) {
	gql := &gqlmodel.Version{}
	copier.Copy(gql, r.version)
	return gql, nil
}
