package logger_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/99designs/gqlgen/graphql"
	"github.com/philosowaffle/traggo/logger"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func TestInit_LoggingWorks(t *testing.T) {
	logger.Init(zerolog.InfoLevel)
	log.Info().Msg("test logging")
}

func TestGQLLog_truncatesLargeQuery(t *testing.T) {
	var buf bytes.Buffer
	oldLogger := log.Logger
	log.Logger = zerolog.New(&buf)
	defer func() {
		log.Logger = oldLogger
	}()

	query := strings.Repeat("a", 10240)
	ctx := context.Background()
	ctx = graphql.WithResponseContext(ctx, graphql.DefaultErrorPresenter, graphql.DefaultRecover)
	ctx = graphql.WithOperationContext(ctx, &graphql.OperationContext{RawQuery: query})
	graphql.AddError(ctx, gqlerror.Errorf("boom"))

	middleware := logger.GQLLog()
	result := middleware(ctx, func(ctx context.Context) *graphql.Response {
		return &graphql.Response{}
	})
	require.NotNil(t, result)

	out := buf.String()
	require.Contains(t, out, "… (truncated, 10240 bytes)")
	require.Less(t, len(out), 3000)
}

func TestGQLLog_withoutOperationContextDoesNotPanic(t *testing.T) {
	var buf bytes.Buffer
	oldLogger := log.Logger
	log.Logger = zerolog.New(&buf)
	defer func() {
		log.Logger = oldLogger
	}()

	ctx := context.Background()
	ctx = graphql.WithResponseContext(ctx, graphql.DefaultErrorPresenter, graphql.DefaultRecover)
	graphql.AddError(ctx, gqlerror.Errorf("boom"))

	middleware := logger.GQLLog()
	require.NotPanics(t, func() {
		result := middleware(ctx, func(ctx context.Context) *graphql.Response {
			return &graphql.Response{}
		})
		require.NotNil(t, result)
	})
	require.Contains(t, buf.String(), "GQL: ")
}
