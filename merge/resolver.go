package merge

import (
	"context"
	"errors"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/device"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/user/password"
)

// ResolverForMerge resolves the account merge mutations.
type ResolverForMerge struct {
	DB                    *gorm.DB
	LoginLimiter          *device.LoginLimiter
	PasswordLoginDisabled bool
}

var (
	errUserPassWrong         = errors.New("username/password combination does not exist")
	errPasswordLoginDisabled = errors.New("password login is disabled, ask an administrator")
)

// MergeAccount merges the account named username into the signed-in user's account, after
// verifying the source account's password. dryRun previews the merge without committing it.
func (r *ResolverForMerge) MergeAccount(ctx context.Context, username string, pass string, mappings []*gqlmodel.InputProfileMergeMapping, dryRun bool) (*gqlmodel.AccountMergeResult, error) {
	target := auth.GetUser(ctx)
	if target == nil {
		return nil, errors.New("you need to login")
	}
	if r.PasswordLoginDisabled {
		return nil, errPasswordLoginDisabled
	}
	// Use the same limiter as password login so a merge cannot be used to bypass throttling.
	if err := r.LoginLimiter.Reserve(username); err != nil {
		return nil, err
	}

	source := model.User{}
	find := r.DB.Where("name = ?", username).Find(&source)
	if find.RecordNotFound() {
		return nil, errUserPassWrong
	}
	if find.Error != nil {
		return nil, find.Error
	}
	if !password.ComparePassword(source.Pass, []byte(pass)) {
		return nil, errUserPassWrong
	}
	r.LoginLimiter.Reset(username)

	return r.run(source.ID, target.ID, mappings, dryRun)
}

// MergeUsers merges any two accounts. It is restricted to administrators by the schema directive.
func (r *ResolverForMerge) MergeUsers(ctx context.Context, sourceID int, targetID int, mappings []*gqlmodel.InputProfileMergeMapping, dryRun bool) (*gqlmodel.AccountMergeResult, error) {
	actor := auth.GetUser(ctx)
	if actor == nil {
		return nil, errors.New("you need to login")
	}
	if sourceID == actor.ID {
		return nil, errors.New("cannot merge the account you are signed in as")
	}
	return r.run(sourceID, targetID, mappings, dryRun)
}

func (r *ResolverForMerge) run(sourceID, targetID int, mappings []*gqlmodel.InputProfileMergeMapping, dryRun bool) (*gqlmodel.AccountMergeResult, error) {
	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	result, err := Accounts(tx, sourceID, targetID, toMappings(mappings))
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	if dryRun {
		if err := tx.Rollback().Error; err != nil {
			return nil, err
		}
	} else {
		if err := tx.Commit().Error; err != nil {
			return nil, err
		}
	}
	return toGQL(result, dryRun), nil
}

func toMappings(in []*gqlmodel.InputProfileMergeMapping) []Mapping {
	out := make([]Mapping, 0, len(in))
	for _, m := range in {
		if m == nil {
			continue
		}
		out = append(out, Mapping{
			SourceProfileID: m.SourceProfileID,
			TargetProfileID: m.TargetProfileID,
			NewProfileName:  m.NewProfileName,
		})
	}
	return out
}

func toGQL(result Result, dryRun bool) *gqlmodel.AccountMergeResult {
	out := &gqlmodel.AccountMergeResult{
		DryRun:          dryRun,
		SourceUsername:  result.SourceUsername,
		TargetUsername:  result.TargetUsername,
		TimeSpans:       result.TimeSpans,
		Tags:            result.Tags,
		Dashboards:      result.Dashboards,
		QuickAddTagSets: result.QuickAddTagSets,
		DevicesRevoked:  result.DevicesRevoked,
		Profiles:        make([]*gqlmodel.ProfileMergeResult, 0, len(result.Profiles)),
		TargetProfiles:  make([]*gqlmodel.Profile, 0, len(result.TargetProfiles)),
	}
	for _, p := range result.TargetProfiles {
		out.TargetProfiles = append(out.TargetProfiles, &gqlmodel.Profile{
			ID:            p.ID,
			Name:          p.Name,
			TimeSpanCount: p.TimeSpanCount,
		})
	}
	for _, p := range result.Profiles {
		pr := &gqlmodel.ProfileMergeResult{
			SourceProfileID:        p.SourceProfileID,
			SourceProfileName:      p.SourceProfileName,
			TargetProfileName:      p.TargetProfileName,
			NewProfile:             p.NewProfile,
			TimeSpans:              p.TimeSpans,
			Tags:                   p.Tags,
			Dashboards:             p.Dashboards,
			QuickAddTagSets:        p.QuickAddTagSets,
			ConflictingTagKeys:     append([]string{}, p.ConflictingTagKeys...),
			RenamedDashboards:      make([]*gqlmodel.MergeRename, 0, len(p.RenamedDashboards)),
			RenamedQuickAddTagSets: make([]*gqlmodel.MergeRename, 0, len(p.RenamedQuickAddTagSets)),
		}
		// A new profile does not exist yet when previewing, so it has no id to report.
		if p.TargetProfileID != nil && !(dryRun && p.NewProfile) {
			id := *p.TargetProfileID
			pr.TargetProfileID = &id
		}
		for _, rename := range p.RenamedDashboards {
			pr.RenamedDashboards = append(pr.RenamedDashboards, &gqlmodel.MergeRename{From: rename.From, To: rename.To})
		}
		for _, rename := range p.RenamedQuickAddTagSets {
			pr.RenamedQuickAddTagSets = append(pr.RenamedQuickAddTagSets, &gqlmodel.MergeRename{From: rename.From, To: rename.To})
		}
		out.Profiles = append(out.Profiles, pr)
	}
	return out
}
