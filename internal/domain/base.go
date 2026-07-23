package domain

import "time"

type BaseModel struct {
	ID        int64      `json:"id" db:"id"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedBy int64      `json:"created_by" db:"created_by"`
	UpdatedBy int64      `json:"updated_by" db:"updated_by"`
}

func (m *BaseModel) SoftDelete() {
	now := time.Now()
	m.DeletedAt = &now
}

func (m *BaseModel) IsDeleted() bool {
	return m.DeletedAt != nil
}

func (m *BaseModel) SetCreatedBy(userID int64) {
	m.CreatedBy = userID
	m.CreatedAt = time.Now()
}

func (m *BaseModel) SetUpdatedBy(userID int64) {
	m.UpdatedBy = userID
	m.UpdatedAt = time.Now()
}
