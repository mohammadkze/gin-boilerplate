package usecase

import (
	"testing"

	"github.com/mohammadkze/gin-boilerplate/internal/mocks"
	"github.com/stretchr/testify/assert"
)

func TestArticleUseCase_Create(t *testing.T) {
	articleRepo := mocks.NewMockArticleRepo()
	uc := NewArticleUseCase(articleRepo)

	t.Run("successful creation", func(t *testing.T) {
		id, err := uc.Create(1, "Test Article", "Test content")
		assert.NoError(t, err)
		assert.Equal(t, int64(1), id)
	})

	t.Run("verify article exists", func(t *testing.T) {
		article, err := uc.One(1, 1)
		assert.NoError(t, err)
		assert.Equal(t, "Test Article", article.Title)
		assert.Equal(t, "Test content", article.Content)
	})
}

func TestArticleUseCase_All(t *testing.T) {
	articleRepo := mocks.NewMockArticleRepo()
	uc := NewArticleUseCase(articleRepo)

	uc.Create(1, "Article 1", "Content 1")
	uc.Create(1, "Article 2", "Content 2")
	uc.Create(2, "Article 3", "Content 3")

	t.Run("get all articles for user 1", func(t *testing.T) {
		articles, err := uc.All(1)
		assert.NoError(t, err)
		assert.Len(t, articles, 2)
	})

	t.Run("get all articles for user 2", func(t *testing.T) {
		articles, err := uc.All(2)
		assert.NoError(t, err)
		assert.Len(t, articles, 1)
	})
}

func TestArticleUseCase_Update(t *testing.T) {
	articleRepo := mocks.NewMockArticleRepo()
	uc := NewArticleUseCase(articleRepo)

	uc.Create(1, "Original Title", "Original Content")

	t.Run("successful update", func(t *testing.T) {
		err := uc.Update(1, 1, "Updated Title", "Updated Content")
		assert.NoError(t, err)

		article, _ := uc.One(1, 1)
		assert.Equal(t, "Updated Title", article.Title)
		assert.Equal(t, "Updated Content", article.Content)
	})

	t.Run("update non-existent article", func(t *testing.T) {
		err := uc.Update(1, 999, "Title", "Content")
		assert.Error(t, err)
	})
}

func TestArticleUseCase_Delete(t *testing.T) {
	articleRepo := mocks.NewMockArticleRepo()
	uc := NewArticleUseCase(articleRepo)

	uc.Create(1, "To Delete", "Content")

	t.Run("successful delete", func(t *testing.T) {
		err := uc.Delete(1, 1)
		assert.NoError(t, err)

		_, err = uc.One(1, 1)
		assert.Error(t, err)
	})

	t.Run("delete non-existent article", func(t *testing.T) {
		err := uc.Delete(1, 999)
		assert.Error(t, err)
	})
}
