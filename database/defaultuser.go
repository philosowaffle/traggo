package database

import (
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/user/password"
)

// EnsureDefaultUser creates the default admin user when no users exist.
func EnsureDefaultUser(db *gorm.DB, name, pass string, strength int) (bool, error) {
	count := new(int)
	if err := db.Model(new(model.User)).Count(count).Error; err != nil {
		return false, err
	}
	if *count > 0 {
		return false, nil
	}
	if err := db.Create(&model.User{
		Name:  name,
		Pass:  password.CreatePassword(pass, strength),
		Admin: true,
	}).Error; err != nil {
		return false, err
	}
	return true, nil
}
