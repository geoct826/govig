package pages

import (
	"net/http"

	"github.com/geoct826/govig/service"
)

func Mount(mux *http.ServeMux) {
	mux.Handle(seedPath, service.Middleware(http.HandlerFunc(seedPagesHTTP)))
}
