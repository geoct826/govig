package main

import (
	"context"
	"fmt"
	"net/http"

	gographql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"

	"backend/graphql"
	"backend/service"

	"google.golang.org/appengine/v2"
)

var schema *gographql.Schema

func main() {
	if err := service.InitJWTKeys(); err != nil {
		fmt.Printf("Warning: Failed to initialize JWT keys: %v\n", err)
	}

	schema = gographql.MustParseSchema(graphql.Schema, &graphql.Resolver{})

	relayHandler := &relay.Handler{Schema: schema}
	graphqlHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Store ResponseWriter in context so resolvers can set cookies
		ctx := r.Context()
		ctx = context.WithValue(ctx, service.ResponseWriterKey, w)
		relayHandler.ServeHTTP(w, r.WithContext(ctx))
	})

	http.Handle("/graphql", service.Middleware(graphqlHandler))
	// Exact /admin and any /admin/* path serve the Angular admin-app SPA (client-side routing).
	http.Handle("/admin", service.Middleware(http.HandlerFunc(angularAppHandler)))
	http.Handle("/admin/", service.Middleware(http.HandlerFunc(angularAppHandler)))
	http.HandleFunc("/graphiql", graphiQLHandler)

	http.Handle("/", service.Middleware(http.HandlerFunc(webassemblyTestHandler)))

	appengine.Main()
}

func angularAppHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "dist/admin-app/browser/index.html")
}

func webassemblyTestHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "dist/react-test/index.html")
}

func graphiQLHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "dist/graphiql.html")
}
