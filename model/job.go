package model

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"google.golang.org/appengine/v2/datastore"
)

const jobKind = "Job"

const (
	JobQueued        = "queued"
	JobRunning       = "running"
	JobRetrying      = "retrying"
	JobSucceeded     = "succeeded"
	JobSkipped       = "skipped"
	JobFailed        = "failed"
	JobEnqueueFailed = "enqueue_failed"
)

var ErrJobNotRetryable = errors.New("job is not eligible for retry")

type Job struct {
	ID           string
	Path         string
	Queue        string
	Status       string
	Outcome      string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ParentID     string
	RetryID      string
	RequestedBy  string `datastore:",noindex"`
	AttemptsJSON string `datastore:",noindex"`
	// Label is the address a mail job sends to. Other job kinds leave it empty.
	Label string `datastore:",noindex"`
}

type JobAttempt struct {
	Retry      int32     `json:"retry"`
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt,omitempty"`
	Outcome    string    `json:"outcome,omitempty"`
}

func (j *Job) Attempts() ([]JobAttempt, error) {
	attempts := []JobAttempt{}
	if j.AttemptsJSON != "" {
		if err := json.Unmarshal([]byte(j.AttemptsJSON), &attempts); err != nil {
			return nil, err
		}
	}
	return attempts, nil
}

func (j *Job) setAttempts(attempts []JobAttempt) error {
	b, err := json.Marshal(attempts)
	if err == nil {
		j.AttemptsJSON = string(b)
	}
	return err
}

func JobGet(ctx context.Context, id string) (*Job, error) {
	var j Job
	if err := getByID(ctx, jobKind, id, &j); err != nil {
		return nil, err
	}
	return &j, nil
}

func JobsPage(ctx context.Context, limit int, cursor string) ([]*Job, string, error) {
	// The built-in timestamp index already breaks ties by entity key.
	q, limit, err := ApplyPage(datastore.NewQuery(jobKind).Order("-CreatedAt"), limit, cursor)
	if err != nil {
		return nil, "", err
	}
	return ReadPage[Job](q.Run(ctx), limit)
}

func JobCreate(ctx context.Context, job Job) error {
	return datastore.RunInTransaction(ctx, func(tx context.Context) error {
		_, err := JobGet(tx, job.ID)
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return putByID(tx, jobKind, job.ID, &job)
		}
		return err
	}, nil)
}

func JobQueueResult(ctx context.Context, id, status, outcome string) error {
	return datastore.RunInTransaction(ctx, func(tx context.Context) error {
		j, err := JobGet(tx, id)
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return nil
		}
		if err != nil {
			return err
		}
		if j.Status != JobQueued && j.Status != JobRetrying {
			return nil
		}
		if status == JobEnqueueFailed && j.Status != JobQueued {
			return nil
		}
		j.Status, j.Outcome, j.UpdatedAt = status, outcome, time.Now()
		return putByID(tx, jobKind, id, j)
	}, nil)
}

// JobStart returns a status when the delivery was already observed.
func JobStart(ctx context.Context, initial Job, retry int32) (string, error) {
	var duplicate string
	err := datastore.RunInTransaction(ctx, func(tx context.Context) error {
		duplicate = ""
		j, err := JobGet(tx, initial.ID)
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			j = &initial
		} else if err != nil {
			return err
		}
		if j.Label == "" {
			j.Label = initial.Label
		}
		if j.Status == JobSucceeded || j.Status == JobSkipped || j.Status == JobFailed {
			duplicate = j.Status
			return nil
		}
		attempts, err := j.Attempts()
		if err != nil {
			return err
		}
		now := time.Now()
		if n := len(attempts); n > 0 {
			last := &attempts[n-1]
			if retry <= last.Retry {
				duplicate = j.Status
				return nil
			}
			if last.FinishedAt.IsZero() {
				last.FinishedAt, last.Outcome = now, "interrupted"
			}
		}
		// shortcut: retain the last 16 attempts, use attempt entities if a queue needs longer history.
		if len(attempts) == 16 {
			attempts = attempts[1:]
		}
		if err := j.setAttempts(append(attempts, JobAttempt{Retry: retry, StartedAt: now})); err != nil {
			return err
		}
		j.Status, j.Outcome, j.UpdatedAt = JobRunning, "", now
		return putByID(tx, jobKind, j.ID, j)
	}, nil)
	return duplicate, err
}

func JobFinish(ctx context.Context, id string, retry int32, status, outcome string) error {
	return datastore.RunInTransaction(ctx, func(tx context.Context) error {
		j, err := JobGet(tx, id)
		if err != nil {
			return err
		}
		attempts, err := j.Attempts()
		if err != nil {
			return err
		}
		if n := len(attempts); j.Status != JobRunning || n == 0 || attempts[n-1].Retry != retry {
			return nil
		}
		now := time.Now()
		last := &attempts[len(attempts)-1]
		last.FinishedAt, last.Outcome = now, outcome
		if err := j.setAttempts(attempts); err != nil {
			return err
		}
		j.Status, j.Outcome, j.UpdatedAt = status, outcome, now
		return putByID(tx, jobKind, id, j)
	}, nil)
}

func JobReserveRetry(ctx context.Context, child Job) error {
	return datastore.RunInTransaction(ctx, func(tx context.Context) error {
		parent, err := JobGet(tx, child.ParentID)
		if err != nil {
			return err
		}
		if parent.Status != JobFailed || parent.RetryID != "" || parent.Path != child.Path {
			return ErrJobNotRetryable
		}
		parent.RetryID, parent.UpdatedAt = child.ID, child.CreatedAt
		if err := putByID(tx, jobKind, parent.ID, parent); err != nil {
			return err
		}
		return putByID(tx, jobKind, child.ID, &child)
	}, &datastore.TransactionOptions{XG: true})
}
