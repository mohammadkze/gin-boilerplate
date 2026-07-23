package scheduler

import (
	"log"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type AuditCleanupTask struct {
	auditUC domain.AuditLogUseCase
}

func NewAuditCleanupTask(auditUC domain.AuditLogUseCase) *AuditCleanupTask {
	return &AuditCleanupTask{auditUC: auditUC}
}

func (t *AuditCleanupTask) Handler(task *domain.ScheduledTask) error {
	retentionDays := 90
	if days, ok := task.Payload["retention_days"].(int); ok && days > 0 {
		retentionDays = days
	}

	deleted, err := t.auditUC.Cleanup(retentionDays)
	if err != nil {
		log.Printf("[AUDIT CLEANUP] Error: %v", err)
		return err
	}

	log.Printf("[AUDIT CLEANUP] Removed %d records older than %d days", deleted, retentionDays)
	return nil
}
