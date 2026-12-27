package quickadd

import "github.com/jinzhu/gorm"

// ResolverForQuickAdd resolves quick-add item specific things.
type ResolverForQuickAdd struct {
	DB *gorm.DB
}
