package timespan

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/profile"
)

// ReplaceTimeSpanTags replaces time span tags.
func (r *ResolverForTimeSpan) ReplaceTimeSpanTags(ctx context.Context, fromExternal gqlmodel.InputTimeSpanTag, toExternal gqlmodel.InputTimeSpanTag, opt gqlmodel.InputReplaceOptions) (*bool, error) {
	userID := auth.GetUser(ctx).ID
	scope, err := profile.Resolve(ctx, r.DB)
	if err != nil {
		return nil, err
	}
	active, err := scope.RequireSingle()
	if err != nil {
		return nil, err
	}
	profileID := active.ID

	from := tagToInternal(fromExternal)
	to := tagToInternal(toExternal)

	if err := TagsExist(r.DB, profileID, []model.TimeSpanTag{from}); err != nil {
		return nil, err
	}
	if err := TagsExist(r.DB, profileID, []model.TimeSpanTag{to}); err != nil {
		return nil, err
	}

	tx := r.DB.Begin()

	hasToKey := tx.Table("time_span_tags as innertst").
		Where(database.QuoteIdent(tx, "innertst.key")+" = ?", to.Key).
		Where("innerts.id = innertst.time_span_id").
		SubQuery()

	if opt.Override == gqlmodel.OverrideModeOverride {
		timeSpanIdsWithExistingToKey := tx.Table("time_spans as innerts").
			Select("id").
			Where("innerts.user_id = ?", userID).
			Where("innerts.profile_id = ?", profileID).
			Where("EXISTS ?", hasToKey).
			SubQuery()

		if err := tx.Where("time_span_id in ?", timeSpanIdsWithExistingToKey).
			Where(database.QuoteIdent(tx, "key")+" = ?", to.Key).
			Delete(new(model.TimeSpanTag)).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	timeSpansIdsOfProfile := tx.Table("time_spans as innerts").
		Select("id").
		Where("innerts.user_id = ?", userID).
		Where("innerts.profile_id = ?", profileID).
		Where("NOT(EXISTS ?)", hasToKey).
		SubQuery()

	update := tx.Model(&model.TimeSpanTag{}).
		Where("time_span_id in ?", timeSpansIdsOfProfile).
		Where(database.QuoteIdent(tx, "key")+" = ? AND string_value = ?", from.Key, from.StringValue).
		Updates(map[string]interface{}{"key": to.Key, "string_value": to.StringValue})
	if update.Error != nil {
		tx.Rollback()
		return nil, update.Error
	}

	if opt.Override == gqlmodel.OverrideModeDiscard {
		profileSpans := tx.Model(new(model.TimeSpan)).
			Select("id").
			Where("user_id = ? AND profile_id = ?", userID, profileID).
			SubQuery()
		if err := tx.Where("time_span_id in ?", profileSpans).
			Where(database.QuoteIdent(tx, "key")+" = ? AND string_value = ?", from.Key, from.StringValue).
			Delete(new(model.TimeSpanTag)).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	commit := tx.Commit()

	return nil, commit.Error
}
