package task

import (
	"net/http"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

const RegisterEmailPath = "/tasks/register-email"

func RegisterTaskName(email string, now time.Time) string {
	return "register-" + helper.FNVHash(email) + "-" + taskStamp(now)
}

func RegisterEmail(w http.ResponseWriter, r *http.Request) {
	task, ok := beginMailTask(w, r, "Register Email", "register payload invalid", "register task name missing")
	if !ok {
		return
	}

	exists, err := model.UserPersonIdCheck(task.ctx, task.person.Id)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	if exists && task.person.Validated {
		sendExistingAccount(w, &task.c, task.email)
		return
	}
	if exists {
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
		return
	}
	invited, err := store.EmailVerificationHas(task.ctx, task.person.Id, store.PurposeInvite)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	if invited {
		dispatchPending(w, &task.c, task.ctx, pendingMail{
			base:     task.base,
			email:    task.email,
			personId: task.person.Id,
			purpose:  store.PurposeInvite,
			taskName: task.taskName,
			subject:  store.MailInvitePending.Subject,
			intro:    store.MailInvitePending.Intro,
			linkPath: store.MailInvitePending.Path,
		})
		return
	}
	service.Event(&task.c, "WARNING", "account.task_skipped", "register has nothing to send for "+task.email)
	w.WriteHeader(http.StatusOK)
}

func sendExistingAccount(w http.ResponseWriter, c *service.ContextDetail, email string) {
	mail := store.MailAccountExists
	if !sendOr500(w, c, email, mail.Subject, func() error {
		return helper.SendRendered(email, mail.Subject, mail.Intro, mail.Path)
	}) {
		return
	}
	w.WriteHeader(http.StatusOK)
}
