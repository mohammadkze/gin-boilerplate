package postgres

import (
	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/jmoiron/sqlx"
)

type userRepo struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *userRepo {
	return &userRepo{db: db}
}

func (r *userRepo) FindByEmail(email string) (*domain.User, error) {
	user := &domain.User{}
	err := r.db.Get(user, `SELECT id, email, password, name, created_at, updated_at, deleted_at, created_by, updated_by 
		FROM public.user WHERE email=LOWER($1) AND deleted_at IS NULL LIMIT 1`, email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepo) FindByID(id int64) (*domain.User, error) {
	user := &domain.User{}
	err := r.db.Get(user, `SELECT id, email, name, created_at, updated_at, deleted_at, created_by, updated_by 
		FROM public.user WHERE id=$1 AND deleted_at IS NULL LIMIT 1`, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepo) Create(user *domain.User) error {
	err := r.db.QueryRow(
		"INSERT INTO public.user(email, password, name) VALUES($1, $2, $3) RETURNING id",
		user.Email, user.Password, user.Name,
	).Scan(&user.ID)
	return err
}

func (r *userRepo) Update(user *domain.User) error {
	_, err := r.db.Exec(
		`UPDATE public.user SET name=$2, email=$3, updated_at=NOW() WHERE id=$1`,
		user.ID, user.Name, user.Email)
	return err
}

func (r *userRepo) SoftDelete(id int64) error {
	_, err := r.db.Exec(`UPDATE public.user SET deleted_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *userRepo) EmailExists(email string) (bool, error) {
	var count int64
	err := r.db.Get(&count, `SELECT count(id) FROM public.user WHERE email=LOWER($1) AND deleted_at IS NULL LIMIT 1`, email)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
