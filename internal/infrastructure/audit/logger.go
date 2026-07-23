package audit

import (
	"sync"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type InMemoryAuditLogger struct {
	logs  []*domain.AuditLog
	count int64
	mu    sync.RWMutex
}

func NewInMemoryAuditLogger() *InMemoryAuditLogger {
	return &InMemoryAuditLogger{
		logs: make([]*domain.AuditLog, 0),
	}
}

func (l *InMemoryAuditLogger) Log(auditLog *domain.AuditLog) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.count++
	auditLog.ID = l.count
	auditLog.CreatedAt = time.Now()

	l.logs = append(l.logs, auditLog)
	return nil
}

func (l *InMemoryAuditLogger) GetUserAuditLogs(userID int64, limit int) ([]*domain.AuditLog, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var result []*domain.AuditLog
	for i := len(l.logs) - 1; i >= 0 && len(result) < limit; i-- {
		if l.logs[i].UserID == userID {
			result = append(result, l.logs[i])
		}
	}

	return result, nil
}

func (l *InMemoryAuditLogger) GetResourceAuditLogs(resource string, resourceID int64) ([]*domain.AuditLog, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var result []*domain.AuditLog
	for i := len(l.logs) - 1; i >= 0; i-- {
		if l.logs[i].Resource == resource && l.logs[i].ResourceID == resourceID {
			result = append(result, l.logs[i])
		}
	}

	return result, nil
}

func (l *InMemoryAuditLogger) GetAuditLogsByAction(action domain.AuditAction, limit int) ([]*domain.AuditLog, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var result []*domain.AuditLog
	for i := len(l.logs) - 1; i >= 0 && len(result) < limit; i-- {
		if l.logs[i].Action == action {
			result = append(result, l.logs[i])
		}
	}

	return result, nil
}

func (l *InMemoryAuditLogger) GetTotalCount() int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.count
}

func (l *InMemoryAuditLogger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.logs = make([]*domain.AuditLog, 0)
	l.count = 0
}
