package postgres

import (
	"errors"
	"fmt"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/jmoiron/sqlx"
)

type articleRepo struct {
	db *sqlx.DB
}

func NewArticleRepository(db *sqlx.DB) *articleRepo {
	return &articleRepo{db: db}
}

func (r *articleRepo) Create(article *domain.Article) (int64, error) {
	var id int64
	err := r.db.QueryRow(
		"INSERT INTO public.article(user_id, title, content) VALUES($1, $2, $3) RETURNING id",
		article.UserID, article.Title, article.Content,
	).Scan(&id)
	return id, err
}

func (r *articleRepo) FindByID(userID, id int64) (*domain.Article, error) {
	article := &domain.Article{}
	err := r.db.Get(article,
		`SELECT a.id, a.user_id, a.title, a.content, a.created_at, a.updated_at, a.deleted_at, a.created_by, a.updated_by 
		 FROM public.article a 
		 WHERE a.user_id=$1 AND a.id=$2 AND a.deleted_at IS NULL LIMIT 1`,
		userID, id)
	if err != nil {
		return nil, err
	}
	return article, nil
}

func (r *articleRepo) FindAllByUser(userID int64) ([]domain.Article, error) {
	var articles []domain.Article
	err := r.db.Select(&articles,
		`SELECT a.id, a.user_id, a.title, a.content, a.created_at, a.updated_at, a.deleted_at, a.created_by, a.updated_by 
		 FROM public.article a 
		 WHERE a.user_id=$1 AND a.deleted_at IS NULL
		 ORDER BY a.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepo) FindAllPaginated(userID int64, pagination *domain.PaginationParams, filter *domain.FilterParams) (*domain.PaginatedResult[domain.Article], error) {
	pagination.SetDefaults()

	baseQuery := "FROM public.article a WHERE a.user_id=$1 AND a.deleted_at IS NULL"
	countQuery := "SELECT COUNT(*) " + baseQuery
	args := []interface{}{userID}

	if filter != nil && filter.Search != "" {
		baseQuery += " AND (a.title ILIKE $2 OR a.content ILIKE $2)"
		countQuery += " AND (a.title ILIKE $2 OR a.content ILIKE $2)"
		args = append(args, "%"+filter.Search+"%")
	}

	var total int64
	err := r.db.Get(&total, countQuery, args...)
	if err != nil {
		return nil, err
	}

	allowedSorts := map[string]bool{"id": true, "title": true, "created_at": true, "updated_at": true}
	sortField := "a.id"
	if allowedSorts[pagination.SortBy] {
		sortField = "a." + pagination.SortBy
	}

	dataQuery := fmt.Sprintf(
		"SELECT a.id, a.user_id, a.title, a.content, a.created_at, a.updated_at, a.deleted_at, a.created_by, a.updated_by %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		baseQuery, sortField, pagination.SortDir, len(args)+1, len(args)+2)

	args = append(args, pagination.Limit, pagination.Offset())

	var articles []domain.Article
	err = r.db.Select(&articles, dataQuery, args...)
	if err != nil {
		return nil, err
	}

	return &domain.PaginatedResult[domain.Article]{
		Data:       articles,
		Total:      total,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalPages: pagination.TotalPages(total),
	}, nil
}

func (r *articleRepo) Update(article *domain.Article) error {
	result, err := r.db.Exec(
		"UPDATE public.article SET title=$3, content=$4, updated_at=NOW() WHERE id=$1 AND user_id=$2",
		article.ID, article.UserID, article.Title, article.Content)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("no records updated")
	}
	return nil
}

func (r *articleRepo) SoftDelete(userID, id int64) error {
	result, err := r.db.Exec(
		"UPDATE public.article SET deleted_at=NOW() WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL",
		id, userID)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("no records deleted")
	}
	return nil
}

func (r *articleRepo) HardDelete(userID, id int64) error {
	result, err := r.db.Exec("DELETE FROM public.article WHERE id=$1 AND user_id=$2", id, userID)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("no records deleted")
	}
	return nil
}

func (r *articleRepo) Restore(userID, id int64) error {
	result, err := r.db.Exec(
		"UPDATE public.article SET deleted_at=NULL WHERE id=$1 AND user_id=$2 AND deleted_at IS NOT NULL",
		id, userID)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("no records restored")
	}
	return nil
}
