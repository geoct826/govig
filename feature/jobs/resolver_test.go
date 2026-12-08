package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/geoct826/govig/feature/account"
	"github.com/geoct826/govig/feature/account/task"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
	"github.com/graph-gophers/graphql-go"
)

func TestMain(m *testing.M) {
	model.SetKnownScopeModels(Scopes)
	os.Exit(dstest.Main(m))
}

func TestJobHistoryAndSafeRetry(t *testing.T) {
	ctx := dstest.Context(t)
	t.Setenv("TASK_QUEUE_SECRET", "jobs-test-secret")
	mux := http.NewServeMux()
	service.MountJob(mux, task.ExpireTokensPath, task.ExpireTokensJob, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "private infrastructure detail", http.StatusInternalServerError)
	})
	accountCtx := context.WithValue(ctx, service.UserIdKey, "job-operator")
	if err := model.ScopeSave(ctx, "job-operator", "job", model.PermRead); err != nil {
		t.Fatal(err)
	}
	resolver := &Resolver{}
	var args struct {
		Limit  *int32
		Cursor *string
	}
	if _, err := resolver.Jobs(ctx, args); err == nil {
		t.Fatal("anonymous jobs query succeeded")
	}

	delivery := func(retry int, authorized bool) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, task.ExpireTokensPath, nil).WithContext(ctx)
		r.Header.Set("X-AppEngine-TaskName", "cleanup-test")
		r.Header.Set("X-AppEngine-QueueName", service.QueueDefault)
		r.Header.Set("X-AppEngine-TaskRetryCount", strconv.Itoa(retry))
		if authorized {
			r.Header.Set("X-Govig-Task-Secret", "jobs-test-secret")
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
	}
	delivery(0, false)
	view, err := resolver.Jobs(accountCtx, args)
	if err != nil || len(view.Items()) != 0 {
		t.Fatalf("untrusted request recorded a job: %v, %v", view, err)
	}
	delivery(0, true)
	view, err = resolver.Jobs(accountCtx, args)
	if err != nil || len(view.Items()) != 1 || view.Items()[0].Status() != model.JobRetrying {
		t.Fatalf("initial failure did not await automatic retry: %v, %v", view, err)
	}
	delivery(0, true)
	delivery(service.DefaultJobRetryLimit, true)
	view, err = resolver.Jobs(accountCtx, args)
	if err != nil || len(view.Items()) != 1 {
		t.Fatalf("job history: %v, %v", view, err)
	}
	job := view.Items()[0]
	attempts, err := job.Attempts()
	if err != nil || job.Status() != model.JobFailed || !job.CanRetry() || len(attempts) != 2 ||
		attempts[0].Outcome() != "handler_error" || attempts[1].Retry() != service.DefaultJobRetryLimit {
		t.Fatalf("exhausted job: %s, %v, %v", job.Status(), attempts, err)
	}
	retryArgs := struct{ ID graphql.ID }{job.ID()}
	if _, err := resolver.JobRetry(accountCtx, retryArgs); err == nil || !strings.Contains(err.Error(), "action not allowed") {
		t.Fatalf("read-only retry: %v", err)
	}
	if err := model.ScopeSave(ctx, "job-operator", "job", model.PermAdmin); err != nil {
		t.Fatal(err)
	}
	child, err := resolver.JobRetry(accountCtx, retryArgs)
	if err != nil {
		t.Fatal(err)
	}
	if child.Status() != model.JobQueued || child.ParentId() == nil || *child.ParentId() != job.ID() ||
		child.RequestedBy() == nil || *child.RequestedBy() != "job-operator" {
		t.Fatalf("retry was not linked to its original job: %+v", child.job)
	}
	if _, err := service.RetryJob(accountCtx, job.job, "second-operator"); !errors.Is(err, model.ErrJobNotRetryable) {
		t.Fatalf("stale retry allowed: %v", err)
	}
	limit := int32(1)
	args.Limit = &limit
	view, err = resolver.Jobs(accountCtx, args)
	if err != nil || len(view.Items()) != 1 || view.Items()[0].ID() != child.ID() || view.NextCursor() == "" {
		t.Fatalf("first page: %v, %v", view, err)
	}
	next := view.NextCursor()
	args.Cursor = &next
	view, err = resolver.Jobs(accountCtx, args)
	if err != nil || len(view.Items()) != 1 || view.Items()[0].CanRetry() {
		t.Fatalf("original job must appear on the next page and be ineligible for retry: %v, %v", view, err)
	}
}

func TestOTPJobHistoryIsRedactedAndReadOnly(t *testing.T) {
	ctx := dstest.Context(t)
	t.Setenv("TASK_QUEUE_SECRET", "")
	mux := http.NewServeMux()
	account.Mount(mux)
	const email = "job-otp@example.test"
	if err := model.PersonSave(ctx, &model.Person{Id: "job-otp-person", Email: email}); err != nil {
		t.Fatal(err)
	}
	sender := helper.EmailSender
	t.Cleanup(func() { helper.EmailSender = sender })
	sent := 0
	helper.EmailSender = func(to, _, text, _ string) error {
		if to != email || !strings.Contains(text, "Code: ") {
			t.Error("expected the OTP worker to send a code")
		}
		sent++
		return nil
	}
	const name = "otp-history-test"
	delivery := func() {
		r := httptest.NewRequest(http.MethodPost, task.OTPEmailPath, strings.NewReader(url.Values{"email": {email}}.Encode())).WithContext(ctx)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-AppEngine-QueueName", service.QueueEmail)
		r.Header.Set("X-AppEngine-TaskName", name)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("OTP task: %d", w.Code)
		}
	}
	delivery()
	delivery()
	rows, _, err := model.JobsPage(ctx, 10, "")
	if err != nil || len(rows) != 1 || sent != 1 {
		t.Fatalf("duplicate OTP delivery: rows=%d, sent=%d, err=%v", len(rows), sent, err)
	}
	job := rows[0]
	if job.Status != model.JobSucceeded || job.Outcome != service.JobMailAccepted {
		t.Fatalf("job did not record provider acceptance: %+v", job)
	}
	raw, err := json.Marshal(job)
	if err != nil || job.Label != email || strings.Contains(string(raw), "Code: ") {
		t.Fatalf("otp history label=%q err=%v raw=%s", job.Label, err, raw)
	}
	job.Status = model.JobFailed
	if service.JobCanRetry(job) {
		t.Fatal("an OTP job cannot be manually retried")
	}
}

func TestMailJobLabelsUseTheRecipient(t *testing.T) {
	ctx := dstest.Context(t)
	t.Setenv("TASK_QUEUE_SECRET", "")
	mux := http.NewServeMux()
	account.Mount(mux)
	deliver := func(path, name, body string) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)).WithContext(ctx)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-AppEngine-QueueName", service.QueueEmail)
		r.Header.Set("X-AppEngine-TaskName", name)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
	}
	deliver(task.EmailChangePath, "email-change-label", "email=old@example.test&next=new@example.test")
	deliver(task.EmailChangedPath, "email-changed-label", "old=previous@example.test&next=current@example.test")
	rows, _, err := model.JobsPage(ctx, 10, "")
	if err != nil || len(rows) != 2 {
		t.Fatalf("history: %v, %v", rows, err)
	}
	got := map[string]string{}
	for _, row := range rows {
		got[row.Path] = row.Label
	}
	if got[task.EmailChangePath] != "new@example.test" || got[task.EmailChangedPath] != "previous@example.test" {
		t.Fatalf("labels: %v", got)
	}
}

func TestTrackedEnqueueAndCancellation(t *testing.T) {
	ctx := dstest.Context(t)
	mux := http.NewServeMux()
	missing := service.JobType{Queue: "missing-jobs-test-queue"}
	service.MountJob(mux, "/tasks/missing-queue-test", missing, func(http.ResponseWriter, *http.Request) {})
	service.MountJob(mux, task.ExpireTokensPath, task.ExpireTokensJob, task.ExpireTokens)

	if err := service.Enqueue(ctx, missing.Queue, "/tasks/missing-queue-test", "enqueue-error-test", url.Values{"private": {"redact-this"}}); err == nil {
		t.Fatal("missing queue accepted a task")
	}
	if err := service.Enqueue(ctx, service.QueueDefault, task.ExpireTokensPath, "cancel-before-delivery-test", nil); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteTask(ctx, service.QueueDefault, "cancel-before-delivery-test"); err != nil {
		t.Fatal(err)
	}
	rows, _, err := model.JobsPage(ctx, 10, "")
	if err != nil || len(rows) != 2 {
		t.Fatalf("history: %v, %v", rows, err)
	}
	if rows[0].Status != model.JobSkipped || rows[0].Outcome != "cancelled" ||
		rows[1].Status != model.JobEnqueueFailed || rows[1].Outcome != "queue_error" {
		t.Fatalf("unexpected outcomes: %+v, %+v", rows[0], rows[1])
	}
}
