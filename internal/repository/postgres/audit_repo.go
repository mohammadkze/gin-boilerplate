package postgres

import (
	"fmt"
	"strings"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/jmoiron/sqlx"
)

type auditLogRepository struct {
	db *sqlx.DB
}

func NewAuditLogRepository(db *sqlx.DB) domain.AuditLogRepository {
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Create(log *domain.AuditLog) error {
	query := `
		INSERT INTO audit_logs (user_id, action, resource, resource_id, details, ip_addr, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`

	return r.db.QueryRow(query,
		log.UserID, log.Action, log.Resource, log.ResourceID,
		log.Details, log.IPAddr, log.UserAgent, log.CreatedAt,
	).Scan(&log.ID)
}

func (r *auditLogRepository) Find(filter *domain.AuditLogFilter) ([]*domain.AuditLog, error) {
	query, args := r.buildQuery(filter, false)

	var logs []*domain.AuditLog
	if err := r.db.Select(&logs, query, args...); err != nil {
		return nil, err
	}

	return logs, nil
}

func (r *auditLogRepository) Count(filter *domain.AuditLogFilter) (int64, error) {
	query, args := r.buildQuery(filter, true)

	var count int64
	if err := r.db.Get(&count, query, args...); err != nil {
		return 0, err
	}

	return count, nil
}

func (r *auditLogRepository) DeleteBefore(date time.Time) (int64, error) {
	query := `DELETE FROM audit_logs WHERE created_at < $1`

	result, err := r.db.Exec(query, date)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func (r *auditLogRepository) buildQuery(filter *domain.AuditLogFilter, countOnly bool) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if filter.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIndex))
		args = append(args, *filter.UserID)
		argIndex++
	}

	if filter.Action != nil {
		conditions = append(conditions, fmt.Sprintf("action = $%d", argIndex))
		args = append(args, *filter.Action)
		argIndex++
	}

	if filter.Resource != "" {
		conditions = append(conditions, fmt.Sprintf("resource = $%d", argIndex))
		args = append(args, filter.Resource)
		argIndex++
	}

	if filter.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, *filter.StartDate)
		argIndex++
	}

	if filter.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, *filter.EndDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	if countOnly {
		return fmt.Sprintf("SELECT COUNT(*) FROM audit_logs %s", whereClause), args
	}

	query := fmt.Sprintf("SELECT id, user_id, action, resource, resource_id, details, ip_addr, user_agent, created_at FROM audit_logs %s ORDER BY created_at DESC", whereClause)

	if filter.Limit > 0 {
		offset := (filter.Page - 1) * filter.Limit
		query += fmt.Sprintf(" LIMIT %d OFFSET %d", filter.Limit, offset)
	}

	return query, args
}
