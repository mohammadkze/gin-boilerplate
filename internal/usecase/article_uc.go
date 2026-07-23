package usecase

import (
	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type articleUC struct {
	articleRepo domain.ArticleRepository
}

func NewArticleUseCase(ar domain.ArticleRepository) *articleUC {
	return &articleUC{articleRepo: ar}
}

func (uc *articleUC) Create(userID int64, title, content string) (int64, error) {
	article := &domain.Article{
		UserID:  userID,
		Title:   title,
		Content: content,
	}
	return uc.articleRepo.Create(article)
}

func (uc *articleUC) One(userID, id int64) (*domain.Article, error) {
	article, err := uc.articleRepo.FindByID(userID, id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	return article, nil
}

func (uc *articleUC) All(userID int64) ([]domain.Article, error) {
	return uc.articleRepo.FindAllByUser(userID)
}

func (uc *articleUC) AllPaginated(userID int64, pagination *domain.PaginationParams, filter *domain.FilterParams) (*domain.PaginatedResult[domain.Article], error) {
	return uc.articleRepo.FindAllPaginated(userID, pagination, filter)
}

func (uc *articleUC) Update(userID, id int64, title, content string) error {
	article := &domain.Article{
		ID:      id,
		UserID:  userID,
		Title:   title,
		Content: content,
	}
	return uc.articleRepo.Update(article)
}

func (uc *articleUC) Delete(userID, id int64) error {
	return uc.articleRepo.SoftDelete(userID, id)
}

func (uc *articleUC) HardDelete(userID, id int64) error {
	return uc.articleRepo.HardDelete(userID, id)
}

func (uc *articleUC) Restore(userID, id int64) error {
	return uc.articleRepo.Restore(userID, id)
}
