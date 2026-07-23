package usecase

import (
	"log"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type auditLogUseCase struct {
	repo domain.AuditLogRepository
}

func NewAuditLogUseCase(repo domain.AuditLogRepository) domain.AuditLogUseCase {
	return &auditLogUseCase{repo: repo}
}

func (uc *auditLogUseCase) Log(userID int64, action domain.AuditAction, resource string, resourceID int64, details, ipAddr, userAgent string) error {
	auditLog := &domain.AuditLog{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Details:    details,
		IPAddr:     ipAddr,
		UserAgent:  userAgent,
		CreatedAt:  time.Now(),
	}

	if err := uc.repo.Create(auditLog); err != nil {
		log.Printf("[AUDIT] Failed to create audit log: %v", err)
		return err
	}

	log.Printf("[AUDIT] user=%d action=%s resource=%s/%d ip=%s", userID, action, resource, resourceID, ipAddr)
	return nil
}

func (uc *auditLogUseCase) Query(filter *domain.AuditLogFilter) ([]*domain.AuditLog, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}

	count, err := uc.repo.Count(filter)
	if err != nil {
		return nil, 0, err
	}

	logs, err := uc.repo.Find(filter)
	if err != nil {
		return nil, 0, err
	}

	return logs, count, nil
}

func (uc *auditLogUseCase) Cleanup(retentionDays int) (int64, error) {
	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	deleted, err := uc.repo.DeleteBefore(cutoff)
	if err != nil {
		return 0, err
	}

	if deleted > 0 {
		log.Printf("[AUDIT] Cleaned up %d audit logs older than %d days", deleted, retentionDays)
	}

	return deleted, nil
}
