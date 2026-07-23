package domain

import "time"

type Article struct {
	ID        int64      `json:"id" db:"id"`
	UserID    int64      `json:"user_id" db:"user_id"`
	Title     string     `json:"title" db:"title"`
	Content   string     `json:"content" db:"content"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedBy int64      `json:"created_by" db:"created_by"`
	UpdatedBy int64      `json:"updated_by" db:"updated_by"`
}

func (a *Article) SoftDelete() {
	now := time.Now()
	a.DeletedAt = &now
}

func (a *Article) IsDeleted() bool {
	return a.DeletedAt != nil
}

type ArticleRepository interface {
	Create(article *Article) (int64, error)
	FindByID(userID, id int64) (*Article, error)
	FindAllByUser(userID int64) ([]Article, error)
	FindAllPaginated(userID int64, pagination *PaginationParams, filter *FilterParams) (*PaginatedResult[Article], error)
	Update(article *Article) error
	SoftDelete(userID, id int64) error
	HardDelete(userID, id int64) error
	Restore(userID, id int64) error
}

type ArticleUseCase interface {
	Create(userID int64, title, content string) (int64, error)
	One(userID, id int64) (*Article, error)
	All(userID int64) ([]Article, error)
	AllPaginated(userID int64, pagination *PaginationParams, filter *FilterParams) (*PaginatedResult[Article], error)
	Update(userID, id int64, title, content string) error
	Delete(userID, id int64) error
	HardDelete(userID, id int64) error
	Restore(userID, id int64) error
}
