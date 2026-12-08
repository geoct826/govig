package task

import (
	"net/http"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/service"

	"google.golang.org/appengine/v2/datastore"
)

const OTPEmailPath = "/tasks/otp-email"

func OTPTaskName(email string, now time.Time) string {
	return "otp-" + helper.FNVHash(email) + "-" + taskStamp(now)
}

func OTPEmail(w http.ResponseWriter, r *http.Request) {
	task, ok := beginMailTask(w, r, "OTP Email", "otp payload invalid", "otp task name missing")
	if !ok {
		return
	}

	rows, keys, err := store.PurposeVerifications(task.ctx, task.person.Id, store.PurposeOTP)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	now := time.Now()
	if code := store.LivePendingToken(rows, store.PurposeOTP, task.taskName, now); code != "" {
		finishOTPMail(w, &task.c, task, code, pendingKey(rows, keys, task.taskName, code))
		return
	}
	blocked, err := store.VerificationAttemptsBlocked(task.ctx, task.person.Id, store.PurposeOTP)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	if blocked {
		service.Event(&task.c, "WARNING", "auth.verification_locked", "verification locked")
		w.WriteHeader(http.StatusOK)
		return
	}
	code, keep, err := store.MintOTP(task.ctx, task.person.Id, task.taskName)
	if err != nil {
		fail(w, &task.c, err)
		return
	}
	finishOTPMail(w, &task.c, task, code, keep)
}

func finishOTPMail(w http.ResponseWriter, c *service.ContextDetail, task mailTask, code string, keep *datastore.Key) {
	mail := store.MailOTPWithCode(code)
	if !sendOr500(w, c, task.email, mail.Subject, func() error {
		return helper.SendRendered(task.email, mail.Subject, mail.Intro, "")
	}) {
		return
	}
	names, relErr := store.ReleaseOthers(task.ctx, task.person.Id, store.PurposeOTP, keep)
	for _, name := range names {
		if err := service.DeleteTask(task.ctx, service.QueueEmail, name); err != nil {
			service.Event(c, "ERROR", "app.error", err.Error())
		}
	}
	if relErr != nil {
		service.Event(c, "ERROR", "app.error", relErr.Error())
	}
	w.WriteHeader(http.StatusOK)
}
