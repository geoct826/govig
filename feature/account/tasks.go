package account

import (
	"net/http"

	"github.com/geoct826/govig/feature/account/task"
	"github.com/geoct826/govig/service"
)

func Mount(mux *http.ServeMux) {
	mail := service.JobType{
		Queue: service.QueueEmail, RetryLimit: service.DefaultJobRetryLimit, MaySkip: true,
		LabelParam: "email",
	}
	for path, handler := range map[string]http.HandlerFunc{
		task.ForgetPasswordEmailPath: task.ForgetPasswordEmail,
		task.RegisterEmailPath:       task.RegisterEmail,
		task.OTPEmailPath:            task.OTPEmail,
		task.ResendEmailPath:         task.ResendEmail,
		task.InviteEmailPath:         task.InviteEmail,
		task.EmailChangePath:         task.EmailChange,
		task.EmailChangedPath:        task.EmailChanged,
	} {
		spec := mail
		switch path {
		case task.EmailChangePath:
			spec.LabelParam = "next"
		case task.EmailChangedPath:
			spec.LabelParam = "old"
		}
		service.MountJob(mux, path, spec, handler)
	}
	service.MountJob(mux, task.ExpireTokensPath, task.ExpireTokensJob, task.ExpireTokens)
	// Local admin bootstrap into the App Engine file Datastore (404 when secret unset).
	mux.Handle(bootstrapPath, service.Middleware(http.HandlerFunc(bootstrapAdminHTTP)))
}
