package task

import (
	"net/http"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

const ResendEmailPath = "/tasks/resend-email"

func ResendTaskName(email string, now time.Time) string {
	return "resend-" + helper.FNVHash(email) + "-" + taskStamp(now)
}

func ResendEmail(w http.ResponseWriter, r *http.Request) {
	task, ok := beginMailTask(w, r, "Resend Email", "resend payload invalid", "resend task name missing")
	if !ok {
		return
	}
	if task.person.Validated {
		service.Event(&task.c, "WARNING", "auth.resend_skipped", "resend skipped for "+task.email)
		w.WriteHeader(http.StatusOK)
		return
	}
	exists, err := model.UserPersonIdCheck(task.ctx, task.person.Id)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	if !exists {
		service.Event(&task.c, "WARNING", "auth.resend_skipped", "resend skipped for "+task.email)
		w.WriteHeader(http.StatusOK)
		return
	}

	dispatchPending(w, &task.c, task.ctx, pendingMail{
		base:     task.base,
		email:    task.email,
		personId: task.person.Id,
		purpose:  store.PurposeRegister,
		taskName: task.taskName,
		subject:  store.MailConfirm.Subject,
		intro:    store.MailConfirm.Intro,
		linkPath: store.MailConfirm.Path,
	})
}
