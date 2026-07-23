package domain

import "time"

type ScheduledTask struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Schedule  string            `json:"schedule"` // cron expression
	Handler   string            `json:"handler"`
	Payload   map[string]interface{} `json:"payload"`
	Enabled   bool              `json:"enabled"`
	LastRun   *time.Time        `json:"last_run,omitempty"`
	NextRun   time.Time         `json:"next_run"`
	CreatedAt time.Time         `json:"created_at"`
}

type Scheduler interface {
	AddTask(task *ScheduledTask) error
	RemoveTask(taskID string) error
	EnableTask(taskID string) error
	DisableTask(taskID string) error
	GetTask(taskID string) (*ScheduledTask, error)
	ListTasks() ([]*ScheduledTask, error)
	Start() error
	Stop() error
}
