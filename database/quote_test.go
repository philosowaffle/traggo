package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuoteIdent_SQLite(t *testing.T) {
	db, err := New("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()

	assert.Equal(t, `"key"`, QuoteIdent(db, "key"))
	assert.Equal(t, `"t"."key"`, QuoteIdent(db, "t.key"))
	assert.Equal(t, `"tag_definitions"."key"`, QuoteIdent(db, "tag_definitions.key"))
	assert.Equal(t, `"we""ird"."k""ey"`, QuoteIdent(db, "we\"ird.k\"ey"))
}
