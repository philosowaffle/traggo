package export

import (
	"encoding/json"
	"io"
)

// WriteJSON writes records as a top-level JSON array. An empty export is [].
func WriteJSON(w io.Writer, recs []Record) error {
	if recs == nil {
		recs = []Record{}
	}
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(recs)
}
