package logger

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/99designs/gqlgen/graphql"
	"github.com/rs/zerolog/log"
)

const maxLoggedQuery = 2048

var (
	passRegEx = regexp.MustCompile(`pass\s*:\s*"(?:[^"\\]|\\.)*"`)
)

// GQLLog logs graphql queries, mutations and errors.
func GQLLog() graphql.ResponseMiddleware {
	return func(ctx context.Context, next graphql.ResponseHandler) *graphql.Response {
		start := time.Now()
		result := next(ctx)
		elapsed := time.Now().Sub(start)
		errs := graphql.GetErrors(ctx)
		var rawQuery string
		if graphql.HasOperationContext(ctx) {
			rawQuery = graphql.GetOperationContext(ctx).RawQuery
		}

		query := truncateQuery(toOneLine(hidePassword(rawQuery)))

		if len(errs) > 0 {
			var errorStrings []string
			for _, err := range errs {
				errorStrings = append(errorStrings, err.Error())
			}

			log.Error().Strs("error", errorStrings).Str("took", elapsed.String()).Msg("GQL: " + query)
		} else if log.Debug().Enabled() {
			log.Debug().Str("took", elapsed.String()).Msg("GQL: " + query)
		}

		return result
	}
}

func truncateQuery(s string) string {
	if len(s) <= maxLoggedQuery {
		return s
	}
	total := len(s)
	end := maxLoggedQuery
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return fmt.Sprintf("%s… (truncated, %d bytes)", s[:end], total)
}

func toOneLine(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || r == '\n' || r == '\r'
	}), " ")
}

func hidePassword(s string) string {
	return passRegEx.ReplaceAllString(s, `pass:"<hidden>"`)
}
