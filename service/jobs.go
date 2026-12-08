package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/geoct826/govig/model"
	"google.golang.org/appengine/v2/taskqueue"
)

// Keep this limit in sync with queue.yaml for the default and email queues.
const DefaultJobRetryLimit = 5

const (
	JobMailAccepted = "mail_accepted"
	JobMailError    = "mail_error"
)

type JobType struct {
	Queue      string
	RetryLimit int32
	AllowCron  bool
	MaySkip    bool
	// Retry returns a fresh, validated payload. A nil policy disables manual retry.
	Retry func(context.Context, *model.Job) (url.Values, error)
	// LabelParam is one form field copied onto the job row. Empty stores nothing.
	LabelParam string
}

var jobTypes sync.Map

func MountJob(mux *http.ServeMux, path string, spec JobType, handler http.HandlerFunc) {
	jobTypes.Store(path, spec)
	mux.Handle(path, Middleware(trackJob(path, spec, handler)))
}

func jobType(path string) (JobType, bool) {
	spec, ok := jobTypes.Load(path)
	if !ok {
		return JobType{}, false
	}
	return spec.(JobType), true
}

func jobID(queue, name string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(queue+"\x00"+name)))
}

func jobLabel(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || strings.ContainsAny(value, "\r\n") || len(value) > 254 {
		return ""
	}
	return value
}

// requestLabel reads one form field and leaves the body for the handler.
func requestLabel(r *http.Request, key string) string {
	if key == "" || r.Body == nil {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		return ""
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return ""
	}
	return jobLabel(values.Get(key))
}

func newJob(queue, path, name string) model.Job {
	now := time.Now()
	return model.Job{
		ID: jobID(queue, name), Path: path, Queue: queue,
		Status: model.JobQueued, CreatedAt: now, UpdatedAt: now,
	}
}

func jobTrackingError(ctx context.Context, err error) {
	if err != nil {
		c := ContextDetail{Ctx: ctx, TranID: GetTranID(ctx), FunctionName: "Job history"}
		Event(&c, "ERROR", EventAppError, "could not update job history")
	}
}

func acknowledgeJobEnqueue(ctx context.Context, job model.Job, err error) {
	if err != nil && !errors.Is(err, taskqueue.ErrTaskAlreadyAdded) {
		jobTrackingError(ctx, model.JobQueueResult(GetGAEContext(ctx), job.ID, model.JobEnqueueFailed, "queue_error"))
	}
}

func JobCanRetry(job *model.Job) bool {
	spec, ok := jobType(job.Path)
	return ok && spec.Retry != nil && job.Status == model.JobFailed && job.RetryID == ""
}

func RetryJob(ctx context.Context, parent *model.Job, actor string) (*model.Job, error) {
	if !JobCanRetry(parent) {
		return nil, model.ErrJobNotRetryable
	}
	spec, _ := jobType(parent.Path)
	params, err := spec.Retry(ctx, parent)
	if err != nil {
		return nil, err
	}
	name, err := model.RandomID()
	if err != nil {
		return nil, err
	}
	job := newJob(spec.Queue, parent.Path, name)
	job.ParentID, job.RequestedBy = parent.ID, actor
	if err := model.JobReserveRetry(GetGAEContext(ctx), job); err != nil {
		return nil, err
	}
	err = enqueueTask(ctx, job.Queue, job.Path, name, params)
	acknowledgeJobEnqueue(ctx, job, err)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

type jobResponse struct {
	*statusRecorder
	outcome string
}

func MarkJobMailOutcome(w http.ResponseWriter, accepted bool) {
	if rec, ok := w.(*jobResponse); ok {
		rec.outcome = JobMailError
		if accepted {
			rec.outcome = JobMailAccepted
		}
	}
}

func trackJob(path string, spec JobType, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := GetGAEContext(r.Context())
		queue, name := r.Header.Get("X-AppEngine-QueueName"), r.Header.Get("X-AppEngine-TaskName")
		retry, limit := int32(0), spec.RetryLimit
		switch {
		case queue == spec.Queue && name != "" && FromQueue(r):
			if count, err := strconv.ParseInt(r.Header.Get("X-AppEngine-TaskRetryCount"), 10, 32); err == nil && count > 0 {
				retry = int32(count)
			}
		case spec.AllowCron && FromCron(r):
			queue, name, limit = "cron", GetTranID(r.Context()), 0
		default:
			handler(w, r)
			return
		}
		job := newJob(queue, path, name)
		job.Label = requestLabel(r, spec.LabelParam)
		duplicate, err := model.JobStart(ctx, job, retry)
		if err != nil {
			// A history outage must preserve delivery through existing task handlers.
			jobTrackingError(ctx, err)
			handler(w, r)
			return
		}
		if duplicate != "" {
			if duplicate == model.JobRunning || duplicate == model.JobRetrying {
				http.Error(w, "attempt already recorded", http.StatusConflict)
			} else {
				w.WriteHeader(http.StatusOK)
			}
			return
		}
		rec := &jobResponse{statusRecorder: &statusRecorder{ResponseWriter: w}}
		finished := false
		defer func() {
			status, outcome := jobAttemptResult(rec, spec.MaySkip, finished, retry, limit)
			saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			jobTrackingError(ctx, model.JobFinish(saveCtx, job.ID, retry, status, outcome))
		}()
		handler(rec, r)
		finished = true
	}
}

func jobAttemptResult(rec *jobResponse, maySkip, finished bool, retry, limit int32) (string, string) {
	if rec.outcome == JobMailAccepted {
		return model.JobSucceeded, JobMailAccepted
	}
	if finished && (rec.status == 0 || rec.status >= 200 && rec.status < 300) {
		if maySkip {
			return model.JobSkipped, "skipped"
		}
		return model.JobSucceeded, "completed"
	}
	outcome := rec.outcome
	if outcome == "" {
		outcome = "handler_error"
	}
	if retry < limit {
		return model.JobRetrying, outcome
	}
	return model.JobFailed, outcome
}
