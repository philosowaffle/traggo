package auth

import (
	"time"

	"github.com/jinzhu/gorm"
	"github.com/jmattheis/go-timemath"
	"github.com/philosowaffle/traggo/model"
	"github.com/rs/zerolog/log"
)

var timeNow = time.Now

// CleanUp clean up expired devices
func CleanUp(db *gorm.DB, interval time.Duration, close chan bool) {
	for {
		select {
		case <-time.After(interval):
			res := db.Where("type = ? AND active_at < ?", model.TypeLongExpiry, timemath.Second.Subtract(timeNow(), model.TypeLongExpiry.Seconds())).
				Or("type = ? AND active_at < ?", model.TypeShortExpiry, timemath.Second.Subtract(timeNow(), model.TypeShortExpiry.Seconds())).
				Or("expires_at IS NOT NULL AND expires_at < ?", timeNow().UTC()).
				Delete(new(model.Device))
			if res.Error != nil {
				log.Warn().Err(res.Error).Msg("failed to remove expired devices")
			} else if res.RowsAffected > 0 {
				log.Debug().Int64("amount", res.RowsAffected).Msg("removed devices")
			}
		case <-close:
			return
		}
	}
}
