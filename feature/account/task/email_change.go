package task

import (
	"net/http"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

const EmailChangePath = "/tasks/email-change"

func EmailChangeTaskName(email string, now time.Time) string {
	return "emailChange-" + helper.FNVHash(email) + "-" + taskStamp(now)
}

func EmailChange(w http.ResponseWriter, r *http.Request) {
	task, ok := beginMailTask(w, r, "Email Change", "email change payload invalid", "email change task name missing")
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
	next, err := model.NormalizeEmail(r.FormValue("next"))
	if err != nil {
		service.Event(&task.c, "WARNING", "auth.email_invalid", "email invalid")
		w.WriteHeader(http.StatusOK)
		return
	}
	if next == task.person.Email {
		service.Event(&task.c, "WARNING", "account.task_skipped", "email change is the current address for "+task.email)
		w.WriteHeader(http.StatusOK)
		return
	}
	ownerId, err := model.PersonEmailCheck(task.ctx, next)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	if ownerId != "" && ownerId != task.person.Id {
		service.Event(&task.c, "WARNING", "auth.email_taken", "email taken for "+next)
		w.WriteHeader(http.StatusOK)
		return
	}

	dispatchPending(w, &task.c, task.ctx, pendingMail{
		base:      task.base,
		email:     next,
		personId:  task.person.Id,
		purpose:   store.PurposeChange,
		taskName:  task.taskName,
		subject:   store.MailEmailChange.Subject,
		intro:     store.MailEmailChange.Intro,
		linkPath:  store.MailEmailChange.Path,
		nextEmail: next,
	})
}
