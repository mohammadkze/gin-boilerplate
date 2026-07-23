package domain

import "time"

type AuditAction string

const (
	AuditActionCreate AuditAction = "CREATE"
	AuditActionRead   AuditAction = "READ"
	AuditActionUpdate AuditAction = "UPDATE"
	AuditActionDelete AuditAction = "DELETE"
	AuditActionLogin  AuditAction = "LOGIN"
	AuditActionLogout AuditAction = "LOGOUT"
)

type AuditLog struct {
	ID        int64       `json:"id" db:"id"`
	UserID    int64       `json:"user_id" db:"user_id"`
	Action    AuditAction `json:"action" db:"action"`
	Resource  string      `json:"resource" db:"resource"`
	ResourceID int64      `json:"resource_id" db:"resource_id"`
	Details   string      `json:"details" db:"details"`
	IPAddr    string      `json:"ip_addr" db:"ip_addr"`
	UserAgent string      `json:"user_agent" db:"user_agent"`
	CreatedAt time.Time   `json:"created_at" db:"created_at"`
}

type AuditLogFilter struct {
	UserID     *int64       `json:"user_id,omitempty"`
	Action     *AuditAction `json:"action,omitempty"`
	Resource   string       `json:"resource,omitempty"`
	StartDate  *time.Time   `json:"start_date,omitempty"`
	EndDate    *time.Time   `json:"end_date,omitempty"`
	Page       int          `json:"page"`
	Limit      int          `json:"limit"`
}

type AuditLogRepository interface {
	Create(log *AuditLog) error
	Find(filter *AuditLogFilter) ([]*AuditLog, error)
	Count(filter *AuditLogFilter) (int64, error)
	DeleteBefore(date time.Time) (int64, error)
}

type AuditLogUseCase interface {
	Log(userID int64, action AuditAction, resource string, resourceID int64, details, ipAddr, userAgent string) error
	Query(filter *AuditLogFilter) ([]*AuditLog, int64, error)
	Cleanup(retentionDays int) (int64, error)
}
