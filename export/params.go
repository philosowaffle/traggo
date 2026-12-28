package export

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/philosowaffle/traggo/model"
)

const dateLayout = "2006-01-02"

// parseBound parses an RFC3339 timestamp or a YYYY-MM-DD date into a wall-clock time.
// A date means 00:00:00 that day, or the end of that day when endOfDay is true.
func parseBound(raw string, endOfDay bool) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, fmt.Errorf("missing time value")
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		return model.Time(parsed).OmitTimeZone(), nil
	}
	if parsed, err := time.Parse(dateLayout, raw); err == nil {
		if endOfDay {
			parsed = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 999999999, time.UTC)
		}
		return parsed, nil
	}
	return time.Time{}, fmt.Errorf("invalid time %q: use RFC3339 or YYYY-MM-DD", raw)
}

func parseRequest(r *http.Request) (format string, from, to time.Time, err error) {
	query := r.URL.Query()
	format = query.Get("format")
	if format != "csv" && format != "json" {
		return "", time.Time{}, time.Time{}, fmt.Errorf("format must be csv or json")
	}
	from, err = parseBound(query.Get("from"), false)
	if err != nil {
		return "", time.Time{}, time.Time{}, fmt.Errorf("from: %w", err)
	}
	to, err = parseBound(query.Get("to"), true)
	if err != nil {
		return "", time.Time{}, time.Time{}, fmt.Errorf("to: %w", err)
	}
	if from.After(to) {
		return "", time.Time{}, time.Time{}, fmt.Errorf("from must not be after to")
	}
	return format, from, to, nil
}
