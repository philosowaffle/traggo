package graphql

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/generated/gqlschema"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/require"
)

var testLimits = Limits{MaxBodyBytes: 262144, ComplexityLimit: 500}

type countingResolver struct {
	gqlschema.ResolverRoot
	versionCalls *atomic.Int64
}

func (c countingResolver) RootQuery() gqlschema.RootQueryResolver {
	return countingRootQuery{RootQueryResolver: c.ResolverRoot.RootQuery(), versionCalls: c.versionCalls}
}

type countingRootQuery struct {
	gqlschema.RootQueryResolver
	versionCalls *atomic.Int64
}

func (c countingRootQuery) Version(ctx context.Context) (*gqlmodel.Version, error) {
	c.versionCalls.Add(1)
	return c.RootQueryResolver.Version(ctx)
}

func newTestHandler(t *testing.T, limits Limits) (http.HandlerFunc, *atomic.Int64) {
	db := test.InMemoryDB(t)
	t.Cleanup(func() {
		db.Close()
	})
	calls := atomic.Int64{}
	resolver := countingResolver{
		ResolverRoot: NewResolver(db.DB, 4, model.Version{Name: "test", Commit: "abc"}, nil),
		versionCalls: &calls,
	}
	return Handler("/gql", resolver, NewDirective(), limits), &calls
}

func postGraphQL(handler http.HandlerFunc, query string) *httptest.ResponseRecorder {
	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		panic(err)
	}
	return postRawGraphQL(handler, string(body))
}

func postRawGraphQL(handler http.HandlerFunc, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/gql", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

type gqlErrorResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func aliasQuery(aliases int) string {
	var b strings.Builder
	b.WriteString("{")
	for i := 0; i < aliases; i++ {
		fmt.Fprintf(&b, "v%d:version{name}", i)
	}
	b.WriteString("}")
	return b.String()
}

func TestHandler_jsonOverHtml(t *testing.T) {
	handler, _ := newTestHandler(t, testLimits)
	req := httptest.NewRequest("GET", "/gql?query="+url.QueryEscape("query {currentUser {name}}"), strings.NewReader(""))
	req.Header.Set("Accept", "text/html;application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	require.Equal(t, "application/graphql-response+json", recorder.Header().Get("Content-Type"))
	require.JSONEq(t, `
{
   "data": { "currentUser": null }
}
`, recorder.Body.String())
}

func TestHandler_htmlIfNotJson(t *testing.T) {
	handler, _ := newTestHandler(t, testLimits)
	req := httptest.NewRequest("get", "/gql", strings.NewReader(""))
	req.Header.Set("Accept", "text/html;application/xml")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	require.Contains(t, recorder.Body.String(), "Traggo Playground")
}

func TestHandler_rejectsOversizedUpstreamRepro(t *testing.T) {
	handler, calls := newTestHandler(t, testLimits)

	start := time.Now()
	recorder := postGraphQL(handler, aliasQuery(50000))
	elapsed := time.Since(start)

	require.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
	require.Contains(t, recorder.Body.String(), "REQUEST_BODY_TOO_LARGE")
	require.Less(t, elapsed, time.Second)
	require.Equal(t, int64(0), calls.Load())
}

func TestHandler_rejectsAliasAmplificationByComplexity(t *testing.T) {
	handler, calls := newTestHandler(t, testLimits)
	// 1000 aliases stay under the 10k parser token limit (about 7k tokens)
	// while exceeding the complexity limit of 500 (2 per alias).
	body := aliasQuery(1000)
	require.Less(t, len(body), int(testLimits.MaxBodyBytes))

	start := time.Now()
	recorder := postGraphQL(handler, body)
	elapsed := time.Since(start)

	require.Less(t, elapsed, time.Second)
	var resp gqlErrorResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp))
	require.NotEmpty(t, resp.Errors)
	require.Equal(t, "COMPLEXITY_LIMIT_EXCEEDED", resp.Errors[0].Extensions["code"])
	require.True(t, len(resp.Data) == 0 || string(resp.Data) == "null")
	require.Equal(t, int64(0), calls.Load())
}

func TestHandler_rejectsChunkedOversizedBody(t *testing.T) {
	handler, calls := newTestHandler(t, testLimits)

	req := httptest.NewRequest(http.MethodPost, "/gql", strings.NewReader(strings.Repeat("a", int(testLimits.MaxBodyBytes)+1024)))
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = -1
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Contains(t, recorder.Body.String(), "request body too large")
	require.Equal(t, int64(0), calls.Load())
}

func TestHandler_rejectsMalformedJSON(t *testing.T) {
	handler, calls := newTestHandler(t, testLimits)

	recorder := postRawGraphQL(handler, `{not json`)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
	require.Contains(t, recorder.Body.String(), "could not be decoded")
	require.Equal(t, int64(0), calls.Load())
}

func TestHandler_rejectsOverParserTokenLimit(t *testing.T) {
	handler, calls := newTestHandler(t, testLimits)

	var b strings.Builder
	b.WriteString("query(")
	for i := 0; i < 6000; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "$a%d:Int", i)
	}
	b.WriteString("){version{name}}")
	require.Less(t, len(b.String()), int(testLimits.MaxBodyBytes))

	recorder := postGraphQL(handler, b.String())

	require.Contains(t, recorder.Body.String(), "exceeded token limit")
	require.Equal(t, int64(0), calls.Load())
}

func TestHandler_allowsNormalQueries(t *testing.T) {
	handler, _ := newTestHandler(t, testLimits)

	recorder := postGraphQL(handler, `{version{name commit}}`)
	require.Equal(t, http.StatusOK, recorder.Code)
	var versionResp struct {
		Data struct {
			Version struct {
				Name   string `json:"name"`
				Commit string `json:"commit"`
			} `json:"version"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &versionResp))
	require.Equal(t, "test", versionResp.Data.Version.Name)
	require.Equal(t, "abc", versionResp.Data.Version.Commit)

	queries := map[string]string{
		"Dashboards":       dashboardsQuery,
		"TimeSpansInRange": timeSpansInRangeQuery,
	}
	for name, query := range queries {
		recorder := postGraphQL(handler, query)
		var resp gqlErrorResponse
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp), name)
		for _, err := range resp.Errors {
			require.NotEqual(t, "COMPLEXITY_LIMIT_EXCEEDED", err.Extensions["code"], name)
		}
		require.NotContains(t, recorder.Body.String(), "exceeds the limit", name)
	}
}

func TestHandler_allowsIntrospection(t *testing.T) {
	handler, _ := newTestHandler(t, testLimits)

	recorder := postGraphQL(handler, `{__schema{types{name fields{name}}}}`)

	var resp gqlErrorResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp))
	require.Empty(t, resp.Errors)
	require.NotEmpty(t, resp.Data)
	require.NotEqual(t, "null", string(resp.Data))
}

func TestHandler_complexityLimitZeroDisablesLimit(t *testing.T) {
	limits := testLimits
	limits.ComplexityLimit = 0
	handler, calls := newTestHandler(t, limits)

	recorder := postGraphQL(handler, aliasQuery(1000))

	require.NotContains(t, recorder.Body.String(), "COMPLEXITY_LIMIT_EXCEEDED")
	var resp struct {
		Data map[string]struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp))
	require.Len(t, resp.Data, 1000)
	require.Equal(t, int64(1000), calls.Load())
}

const dashboardsQuery = `query Dashboards {
    dashboards {
        __typename
        id
        name
        ranges {
            __typename
            id
            name
            editable
            range {
                __typename
                from
                to
            }
        }
        items {
            __typename
            id
            title
            total
            entryType
            statsSelection {
                __typename
                range {
                    __typename
                    from
                    to
                }
                rangeId
                interval
                tags
                excludeTags {
                    __typename
                    key
                    value
                }
                includeTags {
                    __typename
                    key
                    value
                }
            }
            pos {
                __typename
                mobile {
                    __typename
                    w
                    h
                    x
                    y
                    minH
                    minW
                }
                desktop {
                    __typename
                    w
                    h
                    x
                    y
                    minH
                    minW
                }
            }
        }
    }
}`

const timeSpansInRangeQuery = `query TimeSpansInRange($start: Time!, $end: Time!) {
    timeSpans(fromInclusive: $start, toInclusive: $end) {
        __typename
        timeSpans {
            __typename
            id
            start
            end
            tags {
                __typename
                key
                value
            }
            oldStart
            note
        }
        cursor {
            __typename
            startId
            offset
            pageSize
        }
    }
}`
