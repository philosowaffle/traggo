package profile

import (
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/model"
)

func timeSpanCount(db *gorm.DB, profileID int) (int, error) {
	var count int
	err := db.Model(new(model.TimeSpan)).Where("profile_id = ?", profileID).Count(&count).Error
	return count, err
}
