package tag

import (
	"context"
	"fmt"
	"strings"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
	"github.com/rs/zerolog/log"
)

// RemoveTag removes a tag.
func (r *ResolverForTag) RemoveTag(ctx context.Context, key string) (*gqlmodel.TagDefinition, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	tag, isGlobal, err := findTag(r.DB, userID, scope, key)
	if err != nil {
		return nil, err
	}

	filter := dashboardsVisibleInProfile
	profileID := 0
	if isGlobal {
		filter = dashboardsOfUser
	} else {
		profileID = scope.Single.ID
	}

	usedInEntries, err := entriesUsingTag(r.DB, userID, profileID, filter, tag.Key)
	if err != nil {
		return nil, err
	}
	if len(usedInEntries) > 0 {
		dashboard := &model.Dashboard{ID: usedInEntries[0].DashboardID}
		// Best-effort lookup: this only enriches the error message, so a failure falls back to a blank dashboard name.
		if err := r.DB.Find(dashboard).Error; err != nil {
			log.Warn().Err(err).Int("dashboardID", dashboard.ID).Msg("tag remove: unable to load dashboard for error message")
		}
		return nil, fmt.Errorf("tag '%s' is used in dashboard '%s' entry '%s', remove this reference before deleting the tag", key, dashboard.Name, usedInEntries[0].Title)
	}

	var overrides map[int]model.TagProfileOverride
	if isGlobal {
		overrides, err = loadOverridesForKey(r.DB, userID, tag.Key)
		if err != nil {
			return nil, err
		}
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	fail := func(err error) (*gqlmodel.TagDefinition, error) {
		tx.Rollback()
		return nil, err
	}

	if isGlobal {
		if err := tx.Where("user_id = ? AND profile_id IS NULL", userID).
			Where(lowerKeyExpr(tx)+" = ?", strings.ToLower(tag.Key)).
			Delete(new(model.TagDefinition)).Error; err != nil {
			return fail(err)
		}
		timeSpansOfUser := tx.Model(new(model.TimeSpan)).
			Select("id").
			Where("user_id = ?", userID).
			SubQuery()
		if err := tx.
			Where("time_span_id in ?", timeSpansOfUser).
			Where(database.QuoteIdent(tx, "key")+" = ?", tag.Key).
			Delete(new(model.TimeSpanTag)).Error; err != nil {
			return fail(err)
		}
		if err := tx.Where("user_id = ?", userID).
			Where(lowerKeyExpr(tx)+" = ?", strings.ToLower(tag.Key)).
			Delete(new(model.TagProfileOverride)).Error; err != nil {
			return fail(err)
		}
	} else {
		if err := tx.Where("user_id = ? AND profile_id = ?", userID, profileID).
			Where(lowerKeyExpr(tx)+" = ?", strings.ToLower(tag.Key)).
			Delete(new(model.TagDefinition)).Error; err != nil {
			return fail(err)
		}
		timeSpansIdsOfProfile := tx.Model(new(model.TimeSpan)).
			Select("id").
			Where("user_id = ? AND profile_id = ?", userID, profileID).
			SubQuery()
		if err := tx.
			Where("time_span_id in ?", timeSpansIdsOfProfile).
			Where(database.QuoteIdent(tx, "key")+" = ?", tag.Key).
			Delete(new(model.TimeSpanTag)).Error; err != nil {
			return fail(err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}
	return toExternal(tag, overrides, activeProfileID(scope)), nil
}
