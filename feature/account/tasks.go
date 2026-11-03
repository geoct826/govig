package account

import (
	"net/http"

	"github.com/geoct826/govig/feature/account/task"
	"github.com/geoct826/govig/service"
)

func Mount(mux *http.ServeMux) {
	handle(mux, task.ForgetPasswordEmailPath, task.ForgetPasswordEmail)
	handle(mux, task.RegisterEmailPath, task.RegisterEmail)
	handle(mux, task.ResendEmailPath, task.ResendEmail)
	handle(mux, task.InviteEmailPath, task.InviteEmail)
	handle(mux, task.EmailChangePath, task.EmailChange)
	handle(mux, task.EmailChangedPath, task.EmailChanged)
	handle(mux, task.ExpireTokensPath, task.ExpireTokens)
	// Local admin bootstrap into the App Engine file Datastore (404 when secret unset).
	handle(mux, bootstrapPath, bootstrapAdminHTTP)
}

func handle(mux *http.ServeMux, path string, handler http.HandlerFunc) {
	mux.Handle(path, service.Middleware(handler))
}
