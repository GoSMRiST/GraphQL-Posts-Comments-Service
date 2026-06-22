package graphql

import (
	"net/http"
	"time"

	"Ozon/internal/transport/graphql/graph"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gorilla/websocket"
	"github.com/vektah/gqlparser/v2/ast"
)

// websocketUpgrader настроен для дев-окружения (любой Origin разрешён).
// Для прод-окружения сюда нужно подставить проверку конкретных доменов.
var websocketUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// NewHandler собирает gqlgen executable schema + транспорты (HTTP GET/POST и
// WebSocket для подписок) в один http.Handler, который монтируется на /query.
func NewHandler(resolver *graph.Resolver) http.Handler {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second,
		Upgrader:              websocketUpgrader,
	})
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	return srv
}

// PlaygroundHandler отдаёт GraphQL Playground для ручной проверки запросов.
func PlaygroundHandler(queryPath string) http.Handler {
	return playground.Handler("GraphQL playground", queryPath)
}
