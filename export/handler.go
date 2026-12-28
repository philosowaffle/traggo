package export

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/profile"
	"github.com/rs/zerolog/log"
)

// Handler serves GET /export/timespans for the authenticated user's active profile scope.
func Handler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := auth.GetUser(r.Context())
		if user == nil {
			http.Error(w, "you need to login", http.StatusUnauthorized)
			return
		}
		format, from, to, err := parseRequest(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		scope, err := profile.Resolve(r.Context(), db)
		if err != nil {
			if errors.Is(err, profile.ErrProfileNotFound) {
				http.Error(w, "profile not found", http.StatusNotFound)
				return
			}
			log.Error().Err(err).Msg("Failed to resolve profile for export")
			http.Error(w, "failed to resolve profile", http.StatusInternalServerError)
			return
		}
		spans, err := Load(db, user.ID, scope.IDs, from, to)
		if err != nil {
			log.Error().Err(err).Msg("Failed to load time spans for export")
			http.Error(w, "failed to load time spans", http.StatusInternalServerError)
			return
		}
		records := make([]Record, 0, len(spans))
		for _, span := range spans {
			records = append(records, ToRecord(span))
		}

		var body bytes.Buffer
		if format == "csv" {
			err = WriteCSV(&body, records)
		} else {
			err = WriteJSON(&body, records)
		}
		if err != nil {
			log.Error().Err(err).Msg("Failed to encode time span export")
			http.Error(w, "failed to encode export", http.StatusInternalServerError)
			return
		}

		contentType := "application/json; charset=utf-8"
		if format == "csv" {
			contentType = "text/csv; charset=utf-8"
		}
		filename := fmt.Sprintf("traggo-timespans-%s_%s.%s", from.Format(dateLayout), to.Format(dateLayout), format)
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		w.Header().Set("Cache-Control", "no-store")
		if _, err := w.Write(body.Bytes()); err != nil {
			log.Error().Err(err).Msg("Failed to write time span export")
		}
	}
}
