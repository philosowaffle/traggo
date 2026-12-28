package export

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
)

var csvHeader = []string{"start", "end", "duration_seconds", "tags", "note"}

// WriteCSV writes records as RFC 4180 CSV with a header row and CRLF line endings.
func WriteCSV(w io.Writer, recs []Record) error {
	writer := csv.NewWriter(w)
	writer.UseCRLF = true
	if err := writer.Write(csvHeader); err != nil {
		return err
	}
	for _, rec := range recs {
		end := ""
		if rec.End != nil {
			end = *rec.End
		}
		duration := ""
		if rec.DurationSeconds != nil {
			duration = strconv.FormatInt(*rec.DurationSeconds, 10)
		}
		tags := make([]string, 0, len(rec.Tags))
		for _, tag := range rec.Tags {
			tags = append(tags, tag.Key+":"+tag.Value)
		}
		row := []string{rec.Start, end, duration, strings.Join(tags, ";"), rec.Note}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
