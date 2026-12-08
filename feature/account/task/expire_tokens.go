package task

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

const ExpireTokensPath = "/tasks/expire-tokens"

var ExpireTokensJob = service.JobType{
	Queue:      service.QueueDefault,
	RetryLimit: service.DefaultJobRetryLimit,
	AllowCron:  true,
	Retry: func(context.Context, *model.Job) (url.Values, error) {
		// The worker scans the current expiry window and can repeat partial cleanup.
		return nil, nil
	},
}

// ExpireTokens deletes expired refresh sessions and email-verification rows
// (register, invite, reset, change). Cron hits this path; a push delivery also works.
func ExpireTokens(w http.ResponseWriter, r *http.Request) {
	ctx := service.GetGAEContext(r.Context())
	c := service.ContextDetail{
		Ctx:          ctx,
		FunctionName: "Expire Tokens",
		TranID:       service.GetTranID(r.Context()),
	}
	if !service.FromTask(r) {
		service.Event(&c, "WARNING", "auth.forbidden", "queue or cron required")
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	now := time.Now()
	sessions, err := model.SessionsDeleteExpired(ctx, now, 0)
	if err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	taskNames, verifications, err := store.EmailVerificationsDeleteExpired(ctx, now, 0)
	if err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	for _, name := range taskNames {
		if err := service.DeleteTask(ctx, service.QueueEmail, name); err != nil {
			service.Event(&c, "ERROR", "app.error", err.Error())
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
	}
	service.Event(&c, "INFO", "account.expired_cleaned", fmt.Sprintf("sessions=%d verifications=%d", sessions, verifications))
	w.WriteHeader(http.StatusOK)
}
