package profile

import (
	"context"
	"fmt"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/model"
)

// MoveProfileTimeSpans moves every time span (running timers included) from one
// profile to another profile of the same user, copying missing tag definitions.
func (r *ResolverForProfile) MoveProfileTimeSpans(ctx context.Context, fromID int, toID int) (int, error) {
	userID := auth.GetUser(ctx).ID
	if fromID == toID {
		return 0, fmt.Errorf("cannot move time entries to the same profile")
	}
	from := model.Profile{}
	find := r.DB.Where("id = ? AND user_id = ?", fromID, userID).Find(&from)
	if find.RecordNotFound() {
		return 0, fmt.Errorf("profile with id %d does not exist", fromID)
	}
	if find.Error != nil {
		return 0, find.Error
	}
	to := model.Profile{}
	find = r.DB.Where("id = ? AND user_id = ?", toID, userID).Find(&to)
	if find.RecordNotFound() {
		return 0, fmt.Errorf("profile with id %d does not exist", toID)
	}
	if find.Error != nil {
		return 0, find.Error
	}

	tx := r.DB.Begin()
	if tx.Error != nil {
		return 0, tx.Error
	}
	var sourceTags []model.TagDefinition
	if err := tx.Where("user_id = ? AND profile_id = ?", userID, fromID).Find(&sourceTags).Error; err != nil {
		tx.Rollback()
		return 0, err
	}
	for _, tag := range sourceTags {
		var globalCount int
		if err := tx.Model(new(model.TagDefinition)).
			Where("user_id = ? AND profile_id IS NULL", userID).
			Where("LOWER("+database.QuoteIdent(tx, "key")+") = ?", tag.Key).
			Count(&globalCount).Error; err != nil {
			tx.Rollback()
			return 0, err
		}
		if globalCount > 0 {
			continue
		}
		var existing int
		if err := tx.Model(new(model.TagDefinition)).
			Where("user_id = ? AND profile_id = ?", userID, toID).
			Where(database.QuoteIdent(tx, "key")+" = ?", tag.Key).
			Count(&existing).Error; err != nil {
			tx.Rollback()
			return 0, err
		}
		if existing > 0 {
			continue
		}
		targetProfileID := toID
		copied := model.TagDefinition{
			Key:         tag.Key,
			UserID:      userID,
			ProfileID:   &targetProfileID,
			Color:       tag.Color,
			Description: tag.Description,
		}
		if err := tx.Create(&copied).Error; err != nil {
			tx.Rollback()
			return 0, err
		}
	}
	result := tx.Model(new(model.TimeSpan)).
		Where("user_id = ? AND profile_id = ?", userID, fromID).
		Update("profile_id", toID)
	if result.Error != nil {
		tx.Rollback()
		return 0, result.Error
	}
	if err := tx.Commit().Error; err != nil {
		return 0, err
	}
	return int(result.RowsAffected), nil
}
