package domain

import "time"

type Job struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Payload   map[string]interface{} `json:"payload"`
	Status    string                 `json:"status"` // pending, processing, completed, failed
	Retry     int                    `json:"retry"`
	MaxRetry  int                    `json:"max_retry"`
	Error     string                 `json:"error,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type JobProvider interface {
	Enqueue(job *Job) error
	Dequeue() (*Job, error)
	Complete(jobID string) error
	Failed(jobID string, err error) error
	Retry(jobID string) error
	GetJob(jobID string) (*Job, error)
}

type JobHandler func(job *Job) error

type Worker interface {
	RegisterHandler(jobType string, handler JobHandler)
	Start() error
	Stop() error
}
