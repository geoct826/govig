package task

import (
	"net/http"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

const InviteEmailPath = "/tasks/invite-email"

func InviteTaskName(email string, now time.Time) string {
	return "invite-" + helper.FNVHash(email) + "-" + taskStamp(now)
}

func InviteEmail(w http.ResponseWriter, r *http.Request) {
	task, ok := beginMailTask(w, r, "Invite Email", "invite payload invalid", "invite task name missing")
	if !ok {
		return
	}
	exists, err := model.UserPersonIdCheck(task.ctx, task.person.Id)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	if exists {
		service.Event(&task.c, "WARNING", "auth.invite_exists", "invite skipped for "+task.email)
		w.WriteHeader(http.StatusOK)
		return
	}

	dispatchPending(w, &task.c, task.ctx, pendingMail{
		base:     task.base,
		email:    task.email,
		personId: task.person.Id,
		purpose:  store.PurposeInvite,
		taskName: task.taskName,
		subject:  store.MailInvite.Subject,
		intro:    store.MailInvite.Intro,
		linkPath: store.MailInvite.Path,
	})
}
