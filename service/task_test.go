package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEnqueueRejectsPathOutsideTasks(t *testing.T) {
	for _, path := range []string{"", "/graphql", "/tasks", "/tasks/", "/tasks/foo/bar", "/tasks/../graphql", "tasks/foo"} {
		if err := Enqueue(context.Background(), QueueDefault, path, "", nil); err == nil {
			t.Fatalf("path %q accepted", path)
		}
	}
	if err := Enqueue(context.Background(), " ", "/tasks/example", "", nil); err == nil {
		t.Fatal("blank queue accepted")
	}
}

func TestFromQueue(t *testing.T) {
	t.Setenv("TASK_QUEUE_SECRET", "")
	r := httptest.NewRequest(http.MethodPost, "/tasks/example", nil)
	if FromQueue(r) {
		t.Fatal("missing queue header")
	}
	r.Header.Set("X-AppEngine-QueueName", "  ")
	if FromQueue(r) {
		t.Fatal("blank queue header")
	}
	r.Header.Set("X-AppEngine-QueueName", "default")
	if !FromQueue(r) {
		t.Fatal("queue header")
	}
}

func TestFromQueueRequiresSecret(t *testing.T) {
	t.Setenv("TASK_QUEUE_SECRET", "s3cret")
	r := httptest.NewRequest(http.MethodPost, "/tasks/example", nil)
	r.Header.Set("X-AppEngine-QueueName", "email")
	if FromQueue(r) {
		t.Fatal("missing secret")
	}
	r.Header.Set(taskSecretHeader, "wrong")
	if FromQueue(r) {
		t.Fatal("wrong secret")
	}
	r.Header.Set(taskSecretHeader, "s3cret")
	if !FromQueue(r) {
		t.Fatal("matching secret")
	}
}

func TestFromCronAndFromTask(t *testing.T) {
	t.Setenv("TASK_QUEUE_SECRET", "")
	r := httptest.NewRequest(http.MethodPost, "/tasks/example", nil)
	if FromCron(r) || FromTask(r) {
		t.Fatal("untrusted")
	}
	r.Header.Set("X-Appengine-Cron", "true")
	if !FromCron(r) || !FromTask(r) {
		t.Fatal("cron")
	}
	q := httptest.NewRequest(http.MethodPost, "/tasks/example", nil)
	q.Header.Set("X-AppEngine-QueueName", "default")
	if !FromTask(q) || FromCron(q) {
		t.Fatal("queue is FromTask but not FromCron")
	}
}
