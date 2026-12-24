package database

import (
	"strings"

	"github.com/jinzhu/gorm"
)

// QuoteIdent quotes a SQL identifier or dotted identifier (table.column) using the dialect of db.
// Embedded quote characters are escaped by doubling them.
func QuoteIdent(db *gorm.DB, ident string) string {
	parts := strings.Split(ident, ".")
	quote := ""
	if quoted := db.Dialect().Quote(""); len(quoted) >= 2 {
		quote = quoted[:1]
	}
	for i, part := range parts {
		if quote != "" {
			part = strings.ReplaceAll(part, quote, quote+quote)
		}
		parts[i] = db.Dialect().Quote(part)
	}
	return strings.Join(parts, ".")
}
