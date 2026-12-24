package graphql

import (
	"net/http"
	"strings"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/ast"

	"github.com/philosowaffle/traggo/generated/gqlschema"
	"github.com/philosowaffle/traggo/logger"
)

// Limits bounds the cost of a single GraphQL request.
type Limits struct {
	MaxBodyBytes    int64 // > 0
	ComplexityLimit int   // 0 = disabled
}

const parserTokenLimit = 10000

const requestBodyTooLarge = `{"errors":[{"message":"request body too large","extensions":{"code":"REQUEST_BODY_TOO_LARGE"}}]}`

// Handler combines graphql handler and playground handler.
func Handler(endpoint string, resolvers gqlschema.ResolverRoot, directives gqlschema.DirectiveRoot, limits Limits) http.HandlerFunc {
	srv := handler.New(gqlschema.NewExecutableSchema(gqlschema.Config{
		Resolvers:  resolvers,
		Directives: directives,
	}))
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))
	srv.SetParserTokenLimit(parserTokenLimit)
	srv.Use(extension.Introspection{})
	if limits.ComplexityLimit > 0 {
		srv.Use(extension.FixedComplexityLimit(limits.ComplexityLimit))
	}
	srv.AroundResponses(logger.GQLLog())

	playgroundHandler := playground.Handler("Traggo Playground", endpoint)

	return func(writer http.ResponseWriter, request *http.Request) {
		if acceptHTMLAndNotJSON(request) {
			playgroundHandler.ServeHTTP(writer, request)
			return
		}
		if request.ContentLength > limits.MaxBodyBytes {
			writer.Header().Set("Content-Type", "application/json")
			writer.WriteHeader(http.StatusRequestEntityTooLarge)
			_, _ = writer.Write([]byte(requestBodyTooLarge))
			return
		}
		request.Body = http.MaxBytesReader(writer, request.Body, limits.MaxBodyBytes)
		srv.ServeHTTP(writer, request)
	}
}

func acceptHTMLAndNotJSON(request *http.Request) bool {
	val := request.Header.Get("Accept")
	return strings.Contains(val, "text/html") && !strings.Contains(val, "application/json")
}
