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

const ForgetPasswordEmailPath = "/tasks/forget-password-email"

func ForgetPasswordTaskName(email string, now time.Time) string {
	return "forgetPassword-" + helper.FNVHash(email) + "-" + taskStamp(now)
}

func ForgetPasswordEmail(w http.ResponseWriter, r *http.Request) {
	task, ok := beginMailTask(w, r, "Forget Password Email", "forget password payload invalid", "forget password task name missing")
	if !ok {
		return
	}
	if !task.person.Validated {
		service.Event(&task.c, "WARNING", "auth.unverified", "unverified account")
		w.WriteHeader(http.StatusOK)
		return
	}
	exists, err := model.UserPersonIdCheck(task.ctx, task.person.Id)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	if !exists {
		service.Event(&task.c, "WARNING", "auth.email_not_found", "email not found for "+task.email)
		w.WriteHeader(http.StatusOK)
		return
	}
	fresh, err := model.PersonGet(task.ctx, task.person.Id)
	if err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			service.Event(&task.c, "WARNING", "account.person_missing", "person not found")
			w.WriteHeader(http.StatusOK)
			return
		}
		fail(w, &task.c, err)
		return
	}
	if fresh.Email != task.email {
		service.Event(&task.c, "WARNING", "account.task_skipped", "forget password address moved for "+task.email)
		w.WriteHeader(http.StatusOK)
		return
	}

	dispatchPending(w, &task.c, task.ctx, pendingMail{
		base:     task.base,
		email:    task.email,
		personId: task.person.Id,
		purpose:  store.PurposeReset,
		taskName: task.taskName,
		subject:  store.MailReset.Subject,
		intro:    store.MailReset.Intro,
		linkPath: store.MailReset.Path,
	})
}

func fail(w http.ResponseWriter, c *service.ContextDetail, err error) {
	service.Event(c, "ERROR", "app.error", err.Error())
	http.Error(w, "failed", http.StatusInternalServerError)
}
