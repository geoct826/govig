package service

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/geoct826/govig/model"
	"google.golang.org/appengine/v2/taskqueue"
)

const (
	QueueDefault = "default"
	QueueEmail   = "email"

	taskSecretHeader = "X-Govig-Task-Secret"

	// Default path when TASK_QUEUE_SECRET_FILE is unset (matches app.yaml / config/prod.env).
	defaultTaskQueueSecretFile = "env/prod/task_queue_secret"
)

var (
	taskSecretMu   sync.Mutex
	taskSecret     string
	taskSecretRead bool
)

// Enqueue adds one POST task to queue. path must be under /tasks/.
// The caller enqueues before it returns. params stays small: ids, addresses, and a link base.
func Enqueue(ctx context.Context, queue, taskPath, name string, params url.Values) error {
	if err := queueName(queue); err != nil {
		return err
	}
	if !underTasks(taskPath) {
		return fmt.Errorf("task path %q is not under /tasks/", taskPath)
	}
	if spec, ok := jobType(taskPath); ok && spec.Queue == queue {
		if name == "" {
			var err error
			name, err = model.RandomID()
			if err != nil {
				return err
			}
		}
		job := newJob(queue, taskPath, name)
		job.Label = jobLabel(params.Get(spec.LabelParam))
		jobTrackingError(ctx, model.JobCreate(GetGAEContext(ctx), job))
		err := enqueueTask(ctx, queue, taskPath, name, params)
		acknowledgeJobEnqueue(ctx, job, err)
		return err
	}
	return enqueueTask(ctx, queue, taskPath, name, params)
}

func enqueueTask(ctx context.Context, queue, taskPath, name string, params url.Values) error {
	task := taskqueue.NewPOSTTask(taskPath, params)
	task.Name = name
	if secret := taskQueueSecret(); secret != "" {
		if task.Header == nil {
			task.Header = make(http.Header)
		}
		task.Header.Set(taskSecretHeader, secret)
	}
	_, err := taskqueue.Add(GetGAEContext(ctx), task, queue)
	return err
}

func taskQueueSecretFile() string {
	if v := strings.TrimSpace(os.Getenv("TASK_QUEUE_SECRET_FILE")); v != "" {
		return v
	}
	return defaultTaskQueueSecretFile
}

// taskQueueSecret returns TASK_QUEUE_SECRET when that env var is set (including empty,
// for tests), otherwise the trimmed contents of TASK_QUEUE_SECRET_FILE.
func taskQueueSecret() string {
	if v, ok := os.LookupEnv("TASK_QUEUE_SECRET"); ok {
		return strings.TrimSpace(v)
	}
	taskSecretMu.Lock()
	defer taskSecretMu.Unlock()
	if taskSecretRead {
		return taskSecret
	}
	taskSecretRead = true
	b, err := os.ReadFile(taskQueueSecretFile())
	if err != nil {
		return ""
	}
	taskSecret = strings.TrimSpace(string(b))
	return taskSecret
}

func DeleteTask(ctx context.Context, queue, name string) error {
	if name == "" {
		return nil
	}
	if err := queueName(queue); err != nil {
		return err
	}
	err := taskqueue.Delete(GetGAEContext(ctx), &taskqueue.Task{Name: name}, queue)
	if err == nil || taskGone(err) {
		jobTrackingError(ctx, model.JobQueueResult(GetGAEContext(ctx), jobID(queue, name), model.JobSkipped, "cancelled"))
		return nil
	}
	return err
}

func taskGone(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "UNKNOWN_TASK") || strings.Contains(msg, "TOMBSTONED_TASK")
}

func queueName(queue string) error {
	if strings.TrimSpace(queue) == "" {
		return fmt.Errorf("queue name is empty")
	}
	return nil
}

func underTasks(p string) bool {
	if p == "" || path.Clean(p) != p {
		return false
	}
	rest, ok := strings.CutPrefix(p, "/tasks/")
	return ok && rest != "" && !strings.Contains(rest, "/")
}

// FromQueue reports whether this request is a trusted push-queue delivery.
// App Engine sets X-AppEngine-QueueName and strips it from outside requests.
// When a task secret is configured, the request must also carry it in
// X-Govig-Task-Secret (Enqueue adds it). shortcut: no secret file/env → queue header only.
func FromQueue(r *http.Request) bool {
	if strings.TrimSpace(r.Header.Get("X-AppEngine-QueueName")) == "" {
		return false
	}
	want := taskQueueSecret()
	if want == "" {
		return true
	}
	got := r.Header.Get(taskSecretHeader)
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// FromCron reports whether this request is a trusted App Engine Cron delivery.
// App Engine sets X-Appengine-Cron: true and strips it from outside requests.
func FromCron(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Appengine-Cron")), "true")
}

// FromTask is a trusted worker: push queue or cron.
func FromTask(r *http.Request) bool {
	return FromQueue(r) || FromCron(r)
}
