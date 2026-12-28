package export

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteCSV(t *testing.T) {
	note := "Fixed \"export\", wrote tests\nsecond line"
	end := "2026-12-01T10:30:00-07:00"
	duration := int64(5400)
	recs := []Record{
		{
			Start:           "2026-12-01T09:00:00-07:00",
			End:             &end,
			DurationSeconds: &duration,
			Tags: []Tag{
				{Key: "project", Value: "traggo"},
				{Key: "type", Value: "dev"},
			},
			Note: note,
		},
		{
			Start: "2026-12-28T08:00:00-07:00",
			Tags:  []Tag{{Key: "project", Value: "traggo"}},
			Note:  "",
		},
	}

	var buffer bytes.Buffer
	require.NoError(t, WriteCSV(&buffer, recs))
	raw := buffer.String()
	assert.True(t, strings.HasPrefix(raw, "start,end,duration_seconds,tags,note\r\n"))
	assert.Contains(t, raw, "project:traggo;type:dev")
	assert.Contains(t, raw, `"Fixed ""export"", wrote tests`)

	reader := csv.NewReader(strings.NewReader(raw))
	rows, err := reader.ReadAll()
	require.NoError(t, err)
	require.Len(t, rows, 3)
	assert.Equal(t, []string{"start", "end", "duration_seconds", "tags", "note"}, rows[0])
	assert.Equal(t, []string{
		"2026-12-01T09:00:00-07:00",
		"2026-12-01T10:30:00-07:00",
		"5400",
		"project:traggo;type:dev",
		note,
	}, rows[1])
	assert.Equal(t, []string{
		"2026-12-28T08:00:00-07:00",
		"",
		"",
		"project:traggo",
		"",
	}, rows[2])
}

func TestWriteCSV_emptyStillWritesHeader(t *testing.T) {
	var buffer bytes.Buffer
	require.NoError(t, WriteCSV(&buffer, nil))
	assert.Equal(t, "start,end,duration_seconds,tags,note\r\n", buffer.String())
}
