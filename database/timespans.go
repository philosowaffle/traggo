package database

import (
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/model"
	"github.com/rs/zerolog/log"
)

const (
	timeSpanUserTimeMarker     = "timespan-user-time-v1"
	timeSpanMigrationBatchSize = 500
	maxTimeZoneOffsetSeconds   = 14 * 60 * 60
)

// migrateTimeSpanUserTimes repairs existing time span rows to the ADR 005
// invariant: both user-time columns are wall-clock values in the span's single
// OffsetUTC, so end_user_time - start_user_time equals real elapsed time.
//
// It runs once, tracked by a schema marker, in a single transaction. Rows are
// only updated with UpdateColumns, so ids, tags and notes are never touched,
// and running timers keep their NULL end columns. The pass is also idempotent
// on its own if the marker is missing.
func migrateTimeSpanUserTimes(db *gorm.DB) error {
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	fail := func(err error) error {
		tx.Rollback()
		return err
	}

	var markerCount int
	if err := tx.Model(new(model.SchemaMarker)).Where("name = ?", timeSpanUserTimeMarker).Count(&markerCount).Error; err != nil {
		return fail(err)
	}
	if markerCount > 0 {
		if err := tx.Commit().Error; err != nil {
			return err
		}
		return nil
	}

	repaired := 0
	lastID := 0
	for {
		var spans []model.TimeSpan
		err := tx.Select("id, start_utc, end_utc, start_user_time, end_user_time, offset_utc").
			Where("id > ?", lastID).
			Order("id asc").
			Limit(timeSpanMigrationBatchSize).
			Find(&spans).Error
		if err != nil {
			return fail(err)
		}
		if len(spans) == 0 {
			break
		}

		for _, span := range spans {
			lastID = span.ID

			startUTC := model.Time(span.StartUTC).OmitTimeZone()
			startUser := model.Time(span.StartUserTime).OmitTimeZone()
			derived := int(startUser.Sub(startUTC).Seconds())
			offset := span.OffsetUTC
			if derived != span.OffsetUTC {
				if derived%60 != 0 || derived > maxTimeZoneOffsetSeconds || derived < -maxTimeZoneOffsetSeconds {
					log.Warn().
						Int("id", span.ID).
						Int("derived_offset", derived).
						Msg("time span user times disagree with offset; leaving row unchanged")
					continue
				}
				offset = derived
			}

			updates := map[string]interface{}{}
			if offset != span.OffsetUTC {
				updates["offset_utc"] = offset
			}
			if span.EndUTC != nil {
				wantEnd := model.UserWallClock(*span.EndUTC, offset)
				if span.EndUserTime == nil || !wantEnd.Equal(model.Time(*span.EndUserTime).OmitTimeZone()) {
					updates["end_user_time"] = wantEnd
				}
			}
			if len(updates) == 0 {
				continue
			}
			if err := tx.Model(new(model.TimeSpan)).Where("id = ?", span.ID).UpdateColumns(updates).Error; err != nil {
				return fail(err)
			}
			repaired++
		}

		if len(spans) < timeSpanMigrationBatchSize {
			break
		}
	}

	if err := tx.Create(&model.SchemaMarker{Name: timeSpanUserTimeMarker}).Error; err != nil {
		return fail(err)
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	if repaired > 0 {
		log.Info().Int("amount", repaired).Msg("repaired time span user-time columns")
	}
	return nil
}
