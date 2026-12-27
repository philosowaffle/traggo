package profile

import "github.com/jinzhu/gorm"

// ResolverForProfile resolves profile-specific things.
type ResolverForProfile struct {
	DB *gorm.DB
}
