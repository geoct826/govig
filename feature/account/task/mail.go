package task

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"

	"google.golang.org/appengine/v2/datastore"
)

type mailTask struct {
	ctx      context.Context
	c        service.ContextDetail
	email    string
	base     string
	taskName string
	person   *model.Person
}

type pendingMail struct {
	base      string
	email     string
	personId  string
	purpose   string
	taskName  string
	subject   string
	intro     string
	linkPath  string
	nextEmail string
}

func taskStamp(now time.Time) string {
	now = now.UTC()
	return now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/int(time.Millisecond))
}

func beginMailTask(w http.ResponseWriter, r *http.Request, functionName, badPayload, missingName string) (mailTask, bool) {
	ctx := service.GetGAEContext(r.Context())
	task := mailTask{
		ctx: ctx,
		c: service.ContextDetail{
			Ctx:          ctx,
			FunctionName: functionName,
			TranID:       service.GetTranID(r.Context()),
		},
	}
	if !service.FromQueue(r) {
		service.Event(&task.c, "WARNING", "auth.forbidden", "queue required")
		http.Error(w, "forbidden", http.StatusForbidden)
		return task, false
	}
	if err := r.ParseForm(); err != nil {
		service.Event(&task.c, "WARNING", "account.task_skipped", badPayload)
		w.WriteHeader(http.StatusOK)
		return task, false
	}
	email, err := model.NormalizeEmail(r.FormValue("email"))
	if err != nil {
		service.Event(&task.c, "WARNING", "auth.email_invalid", "email invalid")
		w.WriteHeader(http.StatusOK)
		return task, false
	}
	base := r.FormValue("base")
	if base == "" {
		base = service.GetPublicBaseURL(r.Context())
	}
	taskName := r.Header.Get("X-AppEngine-TaskName")
	if taskName == "" {
		service.Event(&task.c, "WARNING", "account.task_skipped", missingName)
		w.WriteHeader(http.StatusOK)
		return task, false
	}

	personId, err := model.PersonEmailCheck(ctx, email)
	if err != nil {
		fail(w, &task.c, err)
		return task, false
	}
	if personId == "" {
		service.Event(&task.c, "WARNING", "auth.email_not_found", "email not found for "+email)
		w.WriteHeader(http.StatusOK)
		return task, false
	}
	person, err := model.PersonGet(ctx, personId)
	if err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			service.Event(&task.c, "WARNING", "account.person_missing", "person not found")
			w.WriteHeader(http.StatusOK)
			return task, false
		}
		fail(w, &task.c, err)
		return task, false
	}
	service.NoteUser(ctx, person.Id)
	task.email = email
	task.base = base
	task.taskName = taskName
	task.person = person
	return task, true
}

func dispatchPending(w http.ResponseWriter, c *service.ContextDetail, ctx context.Context, mail pendingMail) {
	rows, keys, err := store.PurposeVerifications(ctx, mail.personId, mail.purpose)
	if err != nil {
		fail(w, c, err)
		return
	}
	now := time.Now()
	if token := store.LivePendingToken(rows, mail.purpose, mail.taskName, now); token != "" {
		finishPendingMail(w, c, ctx, mail, token, pendingKey(rows, keys, mail.taskName, token))
		return
	}
	blocked, err := store.VerificationAttemptsBlocked(ctx, mail.personId, mail.purpose)
	if err != nil {
		fail(w, c, err)
		return
	}
	if blocked {
		service.Event(c, "WARNING", "auth.verification_locked", "verification locked")
		w.WriteHeader(http.StatusOK)
		return
	}
	token, keep, err := store.MintPending(ctx, mail.personId, mail.purpose, mail.taskName, mail.nextEmail)
	if err != nil {
		fail(w, c, err)
		return
	}
	finishPendingMail(w, c, ctx, mail, token, keep)
}

func pendingKey(rows []*store.EmailVerification, keys []*datastore.Key, taskName, token string) *datastore.Key {
	for i, row := range rows {
		if row.TaskName == taskName && row.PendingToken == token {
			return keys[i]
		}
	}
	return nil
}

func finishPendingMail(w http.ResponseWriter, c *service.ContextDetail, ctx context.Context, mail pendingMail, token string, keep *datastore.Key) {
	if !sendOr500(w, c, mail.email, mail.subject, func() error {
		return helper.LinkMail(mail.base, mail.email, mail.subject, mail.intro, mail.linkPath, token)
	}) {
		return
	}
	names, relErr := store.ReleaseOthers(ctx, mail.personId, mail.purpose, keep)
	for _, name := range names {
		if err := service.DeleteTask(ctx, service.QueueEmail, name); err != nil {
			service.Event(c, "ERROR", "app.error", err.Error())
		}
	}
	if relErr != nil {
		service.Event(c, "ERROR", "app.error", relErr.Error())
	}
	w.WriteHeader(http.StatusOK)
}

func sendOr500(w http.ResponseWriter, c *service.ContextDetail, email, subject string, send func() error) bool {
	service.Logger(c, "sending "+subject+" to "+email)
	if err := send(); err != nil {
		service.MarkJobMailOutcome(w, false)
		service.Event(c, "ERROR", "app.error", err.Error())
		http.Error(w, "send failed", http.StatusInternalServerError)
		return false
	}
	service.MarkJobMailOutcome(w, true)
	return true
}
