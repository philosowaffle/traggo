package timespan

import (
	"testing"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/require"
)

func assertTimeSpanExist(t *testing.T, db *test.Database, expected model.TimeSpan) {
	found := new(model.TimeSpan)
	find := db.Preload("Tags").Where("user_id = ?", expected.UserID).Where("id = ?", expected.ID).Find(found)
	require.Nil(t, find.Error)
	require.NotNil(t, found)
	require.Equal(t, expected, *found)
}

func assertTimeSpanCount(t *testing.T, db *test.Database, expected int) {
	count := new(int)
	db.Model(new(model.TimeSpan)).Count(count)
	require.Equal(t, expected, *count)
}
