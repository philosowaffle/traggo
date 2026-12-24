package database

import (
	"strings"

	"github.com/jinzhu/gorm"
)

// QuoteIdent quotes a SQL identifier or dotted identifier (table.column) using the dialect of db.
func QuoteIdent(db *gorm.DB, ident string) string {
	parts := strings.Split(ident, ".")
	for i, part := range parts {
		parts[i] = db.Dialect().Quote(part)
	}
	return strings.Join(parts, ".")
}
