package user

import (
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/user/password"
)

var createPassword = password.CreatePassword

// ResolverForUser resolves user specific things.
type ResolverForUser struct {
	DB           *gorm.DB
	PassStrength int
}
