package mocks

import (
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type MockArticleRepo struct {
	Articles map[int64]*domain.Article
	Counter  int64
}

func NewMockArticleRepo() *MockArticleRepo {
	return &MockArticleRepo{
		Articles: make(map[int64]*domain.Article),
		Counter:  1,
	}
}

func (m *MockArticleRepo) Create(article *domain.Article) (int64, error) {
	article.ID = m.Counter
	article.CreatedAt = time.Now()
	article.UpdatedAt = time.Now()
	m.Counter++
	m.Articles[article.ID] = article
	return article.ID, nil
}

func (m *MockArticleRepo) FindByID(userID, id int64) (*domain.Article, error) {
	if article, ok := m.Articles[id]; ok && article.UserID == userID && article.DeletedAt == nil {
		return article, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockArticleRepo) FindAllByUser(userID int64) ([]domain.Article, error) {
	var articles []domain.Article
	for _, article := range m.Articles {
		if article.UserID == userID && article.DeletedAt == nil {
			articles = append(articles, *article)
		}
	}
	return articles, nil
}

func (m *MockArticleRepo) FindAllPaginated(userID int64, pagination *domain.PaginationParams, filter *domain.FilterParams) (*domain.PaginatedResult[domain.Article], error) {
	pagination.SetDefaults()

	var articles []domain.Article
	for _, article := range m.Articles {
		if article.UserID == userID && article.DeletedAt == nil {
			articles = append(articles, *article)
		}
	}

	total := int64(len(articles))
	start := pagination.Offset()
	end := start + pagination.Limit
	if start > len(articles) {
		start = len(articles)
	}
	if end > len(articles) {
		end = len(articles)
	}

	return &domain.PaginatedResult[domain.Article]{
		Data:       articles[start:end],
		Total:      total,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalPages: pagination.TotalPages(total),
	}, nil
}

func (m *MockArticleRepo) Update(article *domain.Article) error {
	if existing, ok := m.Articles[article.ID]; ok && existing.UserID == article.UserID && existing.DeletedAt == nil {
		existing.Title = article.Title
		existing.Content = article.Content
		existing.UpdatedAt = time.Now()
		return nil
	}
	return domain.ErrNotFound
}

func (m *MockArticleRepo) SoftDelete(userID, id int64) error {
	if article, ok := m.Articles[id]; ok && article.UserID == userID && article.DeletedAt == nil {
		now := time.Now()
		article.DeletedAt = &now
		return nil
	}
	return domain.ErrNotFound
}

func (m *MockArticleRepo) HardDelete(userID, id int64) error {
	if article, ok := m.Articles[id]; ok && article.UserID == userID {
		delete(m.Articles, id)
		return nil
	}
	return domain.ErrNotFound
}

func (m *MockArticleRepo) Restore(userID, id int64) error {
	if article, ok := m.Articles[id]; ok && article.UserID == userID && article.DeletedAt != nil {
		article.DeletedAt = nil
		return nil
	}
	return domain.ErrNotFound
}
