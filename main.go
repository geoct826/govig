package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	gographql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"

	"github.com/geoct826/govig/feature"
	"github.com/geoct826/govig/service"

	"google.golang.org/appengine/v2"
)

func main() {
	if err := service.InitJWTKeys(); err != nil {
		service.Event(nil, "CRITICAL", "jwt.keys", "failed to initialize JWT keys: "+err.Error())
		log.Fatal(err)
	}

	mountApp(http.DefaultServeMux)
	appengine.Main()
}

func mountApp(mux *http.ServeMux) {
	schema := gographql.MustParseSchema(feature.Schema(), feature.Root())
	relayHandler := &relay.Handler{Schema: schema}
	graphqlHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Store ResponseWriter in context so resolvers can set cookies
		ctx := r.Context()
		ctx = context.WithValue(ctx, service.ResponseWriterKey, w)
		relayHandler.ServeHTTP(w, r.WithContext(ctx))
	})

	mux.Handle("/graphql", service.Middleware(service.GraphQLAuth(feature.ClassifyRoot, graphqlHandler)))
	mountTasks(mux)
	mux.Handle("/", service.Middleware(http.HandlerFunc(spaHandler)))
}

func mountTasks(mux *http.ServeMux) {
	feature.MountTasks(mux)
	notFound := service.Middleware(http.HandlerFunc(http.NotFound))
	mux.Handle("/tasks", notFound)
	mux.Handle("/tasks/", notFound)
}

func spaHandler(w http.ResponseWriter, r *http.Request) {
	const root = "dist/app"
	if r.URL.Path != "/" {
		rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		candidate := filepath.Join(root, filepath.FromSlash(rel))
		cleanRoot := filepath.Clean(root)
		clean := filepath.Clean(candidate)
		if clean == cleanRoot || strings.HasPrefix(clean, cleanRoot+string(os.PathSeparator)) {
			if info, err := os.Stat(clean); err == nil && !info.IsDir() {
				http.ServeFile(w, r, clean)
				return
			}
		}
	}
	http.ServeFile(w, r, filepath.Join(root, "index.html"))
}
