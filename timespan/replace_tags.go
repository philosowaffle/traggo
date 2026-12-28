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

	if from.Key == to.Key && from.StringValue == to.StringValue {
		return nil, nil
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	spanIDsWith := func(tag model.TimeSpanTag) ([]int, error) {
		var ids []int
		err := tx.Table("time_spans as tss").
			Joins("JOIN time_span_tags AS tst ON tst.time_span_id = tss.id").
			Where("tss.user_id = ? AND tss.profile_id = ?", userID, profileID).
			Where(database.QuoteIdent(tx, "tst.key")+" = ? AND tst.string_value = ?", tag.Key, tag.StringValue).
			Pluck("tss.id", &ids).Error
		return ids, err
	}

	fromIDs, err := spanIDsWith(from)
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	toIDs, err := spanIDsWith(to)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	hasTo := make(map[int]struct{}, len(toIDs))
	for _, id := range toIDs {
		hasTo[id] = struct{}{}
	}

	seen := make(map[int]struct{}, len(fromIDs))
	var deleteIDs []int
	var updateIDs []int
	for _, id := range fromIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		if _, ok := hasTo[id]; ok {
			deleteIDs = append(deleteIDs, id)
		} else {
			updateIDs = append(updateIDs, id)
		}
	}

	if len(deleteIDs) > 0 {
		if err := tx.Where("time_span_id IN (?)", deleteIDs).
			Where(database.QuoteIdent(tx, "key")+" = ? AND string_value = ?", from.Key, from.StringValue).
			Delete(new(model.TimeSpanTag)).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	if len(updateIDs) > 0 {
		if err := tx.Model(&model.TimeSpanTag{}).
			Where("time_span_id IN (?)", updateIDs).
			Where(database.QuoteIdent(tx, "key")+" = ? AND string_value = ?", from.Key, from.StringValue).
			Updates(map[string]interface{}{"key": to.Key, "string_value": to.StringValue}).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	commit := tx.Commit()

	return nil, commit.Error
}
