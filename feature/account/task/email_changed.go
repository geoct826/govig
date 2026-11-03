package task

import (
	"net/http"
	"time"

	"errors"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"

	"google.golang.org/appengine/v2/datastore"
)

const EmailChangedPath = "/tasks/email-changed"

func EmailChangedTaskName(email string, now time.Time) string {
	return "emailChanged-" + helper.FNVHash(email) + "-" + taskStamp(now)
}

func EmailChanged(w http.ResponseWriter, r *http.Request) {
	ctx := service.GetGAEContext(r.Context())
	c := service.ContextDetail{
		Ctx:          ctx,
		FunctionName: "Email Changed",
		TranID:       service.GetTranID(r.Context()),
	}
	if !service.FromQueue(r) {
		service.Event(&c, "WARNING", "auth.forbidden", "queue required")
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		service.Event(&c, "WARNING", "account.task_skipped", "email changed payload invalid")
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Header.Get("X-AppEngine-TaskName") == "" {
		service.Event(&c, "WARNING", "account.task_skipped", "email changed task name missing")
		w.WriteHeader(http.StatusOK)
		return
	}
	old, err := model.NormalizeEmail(r.FormValue("old"))
	if err != nil {
		service.Event(&c, "WARNING", "auth.email_invalid", "email invalid")
		w.WriteHeader(http.StatusOK)
		return
	}
	next, err := model.NormalizeEmail(r.FormValue("next"))
	if err != nil {
		service.Event(&c, "WARNING", "auth.email_invalid", "email invalid")
		w.WriteHeader(http.StatusOK)
		return
	}
	personId, err := model.PersonEmailCheck(ctx, next)
	if err != nil {
		fail(w, &c, err)
		return
	}
	if personId == "" {
		service.Event(&c, "WARNING", "account.task_skipped", "email changed has no person for "+next)
		w.WriteHeader(http.StatusOK)
		return
	}
	person, err := model.PersonGet(ctx, personId)
	if err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			service.Event(&c, "WARNING", "account.person_missing", "person not found")
			w.WriteHeader(http.StatusOK)
			return
		}
		fail(w, &c, err)
		return
	}
	if person.Email != next {
		service.Event(&c, "WARNING", "account.task_skipped", "email changed address moved for "+old)
		w.WriteHeader(http.StatusOK)
		return
	}
	mail := store.MailEmailChanged(next)
	if !sendOr500(w, &c, old, mail.Subject, func() error {
		return helper.SendRendered(old, mail.Subject, mail.Intro, mail.Path)
	}) {
		return
	}
	w.WriteHeader(http.StatusOK)
}
