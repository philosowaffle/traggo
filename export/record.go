package export

import (
	"time"

	"github.com/philosowaffle/traggo/model"
)

// Tag is a single key/value pair in an exported time span.
type Tag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Record is one exported time span, in the shared JSON field shape.
type Record struct {
	Start           string  `json:"start"`
	End             *string `json:"end"`
	DurationSeconds *int64  `json:"durationSeconds"`
	Tags            []Tag   `json:"tags"`
	Note            string  `json:"note"`
}

// ToRecord converts a stored time span into an export record.
func ToRecord(span model.TimeSpan) Record {
	record := Record{
		Start: span.StartInOffset().Format(time.RFC3339),
		Tags:  make([]Tag, 0, len(span.Tags)),
		Note:  span.Note,
	}
	if end := span.EndInOffset(); end != nil {
		formatted := end.Format(time.RFC3339)
		record.End = &formatted
		duration := int64(span.EndUTC.Sub(span.StartUTC) / time.Second)
		record.DurationSeconds = &duration
	}
	for _, tag := range span.Tags {
		record.Tags = append(record.Tags, Tag{Key: tag.Key, Value: tag.StringValue})
	}
	return record
}
