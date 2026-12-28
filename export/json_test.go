package export

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteJSON(t *testing.T) {
	end := "2026-12-01T10:30:00-07:00"
	duration := int64(5400)
	recs := []Record{
		{
			Start:           "2026-12-01T09:00:00-07:00",
			End:             &end,
			DurationSeconds: &duration,
			Tags:            []Tag{{Key: "project", Value: "traggo"}},
			Note:            `note with <html> & "quotes"`,
		},
		{
			Start: "2026-12-28T08:00:00-07:00",
			Tags:  []Tag{},
			Note:  "",
		},
	}

	var buffer bytes.Buffer
	require.NoError(t, WriteJSON(&buffer, recs))
	raw := buffer.String()
	assert.Contains(t, raw, `"end":null,"durationSeconds":null`)
	assert.Contains(t, raw, `<html> & \"quotes\"`)

	var decoded []map[string]any
	require.NoError(t, json.Unmarshal(buffer.Bytes(), &decoded))
	require.Len(t, decoded, 2)
	assert.Equal(t, "2026-12-01T09:00:00-07:00", decoded[0]["start"])
	assert.Equal(t, "2026-12-01T10:30:00-07:00", decoded[0]["end"])
	assert.Equal(t, float64(5400), decoded[0]["durationSeconds"])
	assert.Equal(t, []any{map[string]any{"key": "project", "value": "traggo"}}, decoded[0]["tags"])
	assert.Nil(t, decoded[1]["end"])
	assert.Nil(t, decoded[1]["durationSeconds"])
	assert.Equal(t, []any{}, decoded[1]["tags"])
}

func TestWriteJSON_emptyInputIsArray(t *testing.T) {
	var buffer bytes.Buffer
	require.NoError(t, WriteJSON(&buffer, nil))
	assert.Equal(t, "[]\n", buffer.String())
}
