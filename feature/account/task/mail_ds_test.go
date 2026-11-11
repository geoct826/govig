package task

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

type sentMail struct {
	to, subject, text, html string
}

func useFakeMail(t *testing.T) *[]sentMail {
	t.Helper()
	t.Setenv("TASK_QUEUE_SECRET", "")
	prev := helper.EmailSender
	var sent []sentMail
	helper.EmailSender = func(to, subject, text, html string) error {
		sent = append(sent, sentMail{to: to, subject: subject, text: text, html: html})
		return nil
	}
	t.Cleanup(func() { helper.EmailSender = prev })
	return &sent
}

func seedMailPerson(t *testing.T, ctx context.Context, email string, validated bool) string {
	t.Helper()
	id, err := model.RandomID()
	if err != nil {
		t.Fatal(err)
	}
	p := &model.Person{
		Id:          id,
		Email:       email,
		FirstName:   "Ada",
		LastName:    "Lovelace",
		Validated:   validated,
		CreatedTime: time.Now().Format(time.RFC3339),
	}
	if err := model.PersonSave(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := model.UserSave(ctx, p.Id); err != nil {
		t.Fatal(err)
	}
	return p.Id
}

func queueMailRequest(t *testing.T, ctx context.Context, path, taskName string, form url.Values) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode())).WithContext(ctx)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-AppEngine-QueueName", service.QueueEmail)
	req.Header.Set("X-AppEngine-TaskName", taskName)
	return req
}

func TestForgetPasswordEmailMintsSendsAndClearsPending(t *testing.T) {
	sent := useFakeMail(t)
	ctx := dstest.Context(t)
	const email = "ada.reset@example.com"
	personId := seedMailPerson(t, ctx, email, true)
	taskName := ForgetPasswordTaskName(email, time.Now())
	form := url.Values{"email": {email}, "base": {"https://example.test"}}
	rec := httptest.NewRecorder()
	ForgetPasswordEmail(rec, queueMailRequest(t, ctx, ForgetPasswordEmailPath, taskName, form))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if len(*sent) != 1 || (*sent)[0].to != email || (*sent)[0].subject != store.MailReset.Subject {
		t.Fatalf("sent: %+v", *sent)
	}
	if !strings.Contains((*sent)[0].text, "https://example.test"+store.MailReset.Path+"#token=") {
		t.Fatalf("link missing from text: %s", (*sent)[0].text)
	}

	rows, _, err := store.PurposeVerifications(ctx, personId, store.PurposeReset)
	if err != nil || len(rows) != 1 || rows[0].PendingToken != "" || rows[0].TaskName != taskName {
		t.Fatalf("after send: %+v %v", rows, err)
	}
}

func TestForgetPasswordEmailSendFailureKeepsPending(t *testing.T) {
	t.Setenv("TASK_QUEUE_SECRET", "")
	prev := helper.EmailSender
	helper.EmailSender = func(string, string, string, string) error {
		return errors.New("smtp down")
	}
	t.Cleanup(func() { helper.EmailSender = prev })

	ctx := dstest.Context(t)
	const email = "ada.fail@example.com"
	personId := seedMailPerson(t, ctx, email, true)
	taskName := ForgetPasswordTaskName(email, time.Now())
	form := url.Values{"email": {email}, "base": {"https://example.test"}}
	rec := httptest.NewRecorder()
	ForgetPasswordEmail(rec, queueMailRequest(t, ctx, ForgetPasswordEmailPath, taskName, form))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}

	rows, _, err := store.PurposeVerifications(ctx, personId, store.PurposeReset)
	if err != nil || len(rows) != 1 || rows[0].PendingToken == "" {
		t.Fatalf("pending should remain: %+v %v", rows, err)
	}
}

func TestResendEmailMintsAndSends(t *testing.T) {
	sent := useFakeMail(t)
	ctx := dstest.Context(t)
	const email = "ada.resend@example.com"
	personId := seedMailPerson(t, ctx, email, false)
	taskName := ResendTaskName(email, time.Now())
	form := url.Values{"email": {email}, "base": {"https://example.test"}}
	rec := httptest.NewRecorder()
	ResendEmail(rec, queueMailRequest(t, ctx, ResendEmailPath, taskName, form))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if len(*sent) != 1 || (*sent)[0].subject != store.MailConfirm.Subject {
		t.Fatalf("sent: %+v", *sent)
	}

	rows, _, err := store.PurposeVerifications(ctx, personId, store.PurposeRegister)
	if err != nil || len(rows) != 1 || rows[0].PendingToken != "" {
		t.Fatalf("after send: %+v %v", rows, err)
	}
}

func TestEmailChangedSendsNotice(t *testing.T) {
	sent := useFakeMail(t)
	ctx := dstest.Context(t)
	const old = "ada.old@example.com"
	const next = "ada.next@example.com"
	_ = seedMailPerson(t, ctx, next, true)
	form := url.Values{"old": {old}, "next": {next}}
	rec := httptest.NewRecorder()
	EmailChanged(rec, queueMailRequest(t, ctx, EmailChangedPath, EmailChangedTaskName(old, time.Now()), form))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	want := store.MailEmailChanged(next)
	if len(*sent) != 1 || (*sent)[0].to != old || (*sent)[0].subject != want.Subject {
		t.Fatalf("sent: %+v want subject %q", *sent, want.Subject)
	}
}
