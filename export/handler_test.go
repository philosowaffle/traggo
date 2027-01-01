package export

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serveExport(handler http.Handler, target string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func exportTarget(format, from, to string) string {
	values := url.Values{}
	if format != "" {
		values.Set("format", format)
	}
	if from != "" {
		values.Set("from", from)
	}
	if to != "" {
		values.Set("to", to)
	}
	return "/export/timespans?" + values.Encode()
}

func authHeader(token string) map[string]string {
	return map[string]string{"Authorization": "traggo " + token}
}

func TestHandler_requiresAuth(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	handler := Handler(db.DB)

	recorder := serveExport(handler, "/export/timespans?format=csv&from=2026-12-01&to=2026-12-31", nil)
	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "you need to login")
}

func TestHandler_acceptsHeaderAndQueryToken(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewDevice(1, "abc", "script")
	user.TimeSpan("2026-12-01T09:00:00Z", "2026-12-01T10:00:00Z")
	handler := auth.Middleware(db.DB, auth.Options{})(Handler(db.DB))
	target := exportTarget("json", "2026-12-01", "2026-12-31")

	recorder := serveExport(handler, target, authHeader("abc"))
	assert.Equal(t, http.StatusOK, recorder.Code)

	recorder = serveExport(handler, "/export/timespans?format=json&from=2026-12-01&to=2026-12-31&token=abc", nil)
	assert.Equal(t, http.StatusOK, recorder.Code)

	recorder = serveExport(handler, target, map[string]string{"Authorization": "Bearer abc"})
	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestHandler_csvResponseAndHeaders(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewDevice(1, "abc", "script")
	span := user.TimeSpan("2026-12-01T16:00:00Z", "2026-12-01T17:30:00Z").Tag("project", "traggo")
	require.NoError(t, db.DB.Model(&model.TimeSpan{}).Where("id = ?", span.TimeSpan.ID).Update("note", `Fixed "export", wrote tests`).Error)
	user.RunningTimeSpan("2026-12-28T15:00:00Z")
	handler := auth.Middleware(db.DB, auth.Options{})(Handler(db.DB))

	recorder := serveExport(handler, exportTarget("csv", "2026-12-01", "2026-12-31"), authHeader("abc"))

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "text/csv; charset=utf-8", recorder.Header().Get("Content-Type"))
	assert.Equal(t, `attachment; filename="traggo-timespans-2026-12-01_2026-12-31.csv"`, recorder.Header().Get("Content-Disposition"))
	assert.Equal(t, "no-store", recorder.Header().Get("Cache-Control"))
	body := recorder.Body.String()
	lines := strings.Split(strings.TrimSuffix(body, "\r\n"), "\r\n")
	require.Len(t, lines, 3)
	assert.Equal(t, "start,end,duration_seconds,tags,note", lines[0])
	assert.Equal(t, `2026-12-01T16:00:00Z,2026-12-01T17:30:00Z,5400,project:traggo,"Fixed ""export"", wrote tests"`, lines[1])
	assert.Equal(t, `2026-12-28T15:00:00Z,,,,`, lines[2])
}

func TestHandler_jsonResponse(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewDevice(1, "abc", "script")
	user.TimeSpan("2026-12-01T16:00:00Z", "2026-12-01T17:30:00Z").Tag("project", "traggo")
	user.RunningTimeSpan("2026-12-28T15:00:00Z")
	handler := auth.Middleware(db.DB, auth.Options{})(Handler(db.DB))

	recorder := serveExport(handler, exportTarget("json", "2026-12-01", "2026-12-31"), authHeader("abc"))

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "application/json; charset=utf-8", recorder.Header().Get("Content-Type"))
	assert.Equal(t, `attachment; filename="traggo-timespans-2026-12-01_2026-12-31.json"`, recorder.Header().Get("Content-Disposition"))
	var records []map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &records))
	require.Len(t, records, 2)
	assert.Equal(t, "2026-12-01T16:00:00Z", records[0]["start"])
	assert.Equal(t, float64(5400), records[0]["durationSeconds"])
	assert.Nil(t, records[1]["end"])
	assert.Nil(t, records[1]["durationSeconds"])
}

func TestHandler_emptyRange(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewDevice(1, "abc", "script")
	handler := auth.Middleware(db.DB, auth.Options{})(Handler(db.DB))

	iso := serveExport(handler, exportTarget("json", "2026-12-01", "2026-12-31"), authHeader("abc"))
	assert.Equal(t, http.StatusOK, iso.Code)
	assert.Equal(t, "[]\n", iso.Body.String())

	csv := serveExport(handler, exportTarget("csv", "2026-12-01", "2026-12-31"), authHeader("abc"))
	assert.Equal(t, http.StatusOK, csv.Code)
	assert.Equal(t, "start,end,duration_seconds,tags,note\r\n", csv.Body.String())
}

func TestHandler_rfc3339BoundsWithOffsets(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewDevice(1, "abc", "script")
	startUTC := test.Time("2026-12-01T16:00:00Z")
	endUTC := test.Time("2026-12-01T17:00:00Z")
	startUser := test.ModelTime("2026-12-01T09:00:00-07:00").OmitTimeZone()
	endUser := test.ModelTime("2026-12-01T10:00:00-07:00").OmitTimeZone()
	require.NoError(t, db.DB.Create(&model.TimeSpan{
		UserID:        user.User.ID,
		ProfileID:     user.Profile.ID,
		StartUTC:      startUTC,
		EndUTC:        &endUTC,
		StartUserTime: startUser,
		EndUserTime:   &endUser,
		OffsetUTC:     -7 * 60 * 60,
	}).Error)
	handler := auth.Middleware(db.DB, auth.Options{})(Handler(db.DB))

	recorder := serveExport(
		handler,
		exportTarget("json", "2026-12-01T09:00:00-07:00", "2026-12-01T10:30:00-07:00"),
		authHeader("abc"),
	)
	assert.Equal(t, http.StatusOK, recorder.Code)
	var records []map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &records))
	assert.Len(t, records, 1)
	assert.Equal(t, `attachment; filename="traggo-timespans-2026-12-01_2026-12-01.json"`, recorder.Header().Get("Content-Disposition"))
}

func TestHandler_badRequests(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewDevice(1, "abc", "script")
	handler := auth.Middleware(db.DB, auth.Options{})(Handler(db.DB))

	tests := []struct {
		name string
		url  string
	}{
		{name: "missing format", url: "/export/timespans?from=2026-12-01&to=2026-12-31"},
		{name: "invalid format", url: "/export/timespans?format=xml&from=2026-12-01&to=2026-12-31"},
		{name: "missing from", url: "/export/timespans?format=csv&to=2026-12-31"},
		{name: "missing to", url: "/export/timespans?format=csv&from=2026-12-01"},
		{name: "invalid from", url: "/export/timespans?format=csv&from=nope&to=2026-12-31"},
		{name: "invalid to", url: "/export/timespans?format=csv&from=2026-12-01&to=nope"},
		{name: "from after to", url: "/export/timespans?format=csv&from=2026-12-31&to=2026-12-01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := serveExport(handler, tt.url, authHeader("abc"))
			assert.Equal(t, http.StatusBadRequest, recorder.Code)
			assert.Contains(t, recorder.Header().Get("Content-Type"), "text/plain")
		})
	}
}

func TestHandler_foreignProfileIsNotFound(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	user.NewDevice(1, "abc", "script")
	other := db.User(2)

	headers := authHeader("abc")
	headers["X-Traggo-Profile"] = "2"
	handler := auth.Middleware(db.DB, auth.Options{})(Handler(db.DB))
	recorder := serveExport(handler, exportTarget("json", "2026-12-01", "2026-12-31"), headers)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "profile not found")
	assert.Greater(t, other.Profile.ID, 0)
}

func TestHandler_profileScopesAndUserIsolation(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1)
	work := user.InProfile("Work")
	user.NewDevice(1, "abc", "script")
	other := db.User(2)
	other.NewDevice(2, "def", "script")

	user.TimeSpan("2026-12-01T09:00:00Z", "2026-12-01T10:00:00Z")
	work.TimeSpan("2026-12-01T11:00:00Z", "2026-12-01T12:00:00Z")
	other.TimeSpan("2026-12-01T13:00:00Z", "2026-12-01T14:00:00Z")

	handler := auth.Middleware(db.DB, auth.Options{})(Handler(db.DB))
	target := exportTarget("json", "2026-12-01", "2026-12-31")

	// Default scope: oldest profile only, never another user.
	recorder := serveExport(handler, target, authHeader("abc"))
	var records []map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &records))
	assert.Len(t, records, 1)
	assert.Equal(t, "2026-12-01T09:00:00Z", records[0]["start"])

	// Explicit single profile.
	headers := authHeader("abc")
	headers["X-Traggo-Profile"] = strconv.Itoa(work.Profile.ID)
	recorder = serveExport(handler, target, headers)
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &records))
	assert.Len(t, records, 1)
	assert.Equal(t, "2026-12-01T11:00:00Z", records[0]["start"])

	// All profiles of the requesting user.
	headers["X-Traggo-Profile"] = "all"
	recorder = serveExport(handler, target, headers)
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &records))
	assert.Len(t, records, 2)
	assert.Equal(t, "2026-12-01T09:00:00Z", records[0]["start"])
	assert.Equal(t, "2026-12-01T11:00:00Z", records[1]["start"])
}
