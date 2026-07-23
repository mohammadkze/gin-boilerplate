package http

import (
	"net/http"
	"strconv"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	uc domain.ArticleUseCase
}

func NewArticleHandler(uc domain.ArticleUseCase) *ArticleHandler {
	return &ArticleHandler{uc: uc}
}

type CreateArticleRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func (h *ArticleHandler) Create(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request")
		return
	}

	id, err := h.uc.Create(userID, req.Title, req.Content)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusCreated, "Article created", gin.H{"id": id})
}

func (h *ArticleHandler) One(c *gin.Context) {
	userID := c.GetInt64("userID")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	article, err := h.uc.One(userID, id)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusOK, "Article found", article)
}

func (h *ArticleHandler) All(c *gin.Context) {
	userID := c.GetInt64("userID")

	if c.Query("page") != "" || c.Query("limit") != "" {
		h.AllPaginated(c, userID)
		return
	}

	articles, err := h.uc.All(userID)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusOK, "Articles retrieved", articles)
}

func (h *ArticleHandler) AllPaginated(c *gin.Context, userID int64) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	sortBy := c.DefaultQuery("sort_by", "id")
	sortDir := c.DefaultQuery("sort_dir", "DESC")
	search := c.Query("search")

	pagination := &domain.PaginationParams{
		Page:    page,
		Limit:   limit,
		SortBy:  sortBy,
		SortDir: sortDir,
	}

	filter := &domain.FilterParams{
		Search: search,
	}

	result, err := h.uc.AllPaginated(userID, pagination, filter)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusOK, "Articles retrieved", result)
}

func (h *ArticleHandler) Update(c *gin.Context) {
	userID := c.GetInt64("userID")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var req CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request")
		return
	}

	err = h.uc.Update(userID, id, req.Title, req.Content)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusOK, "Article updated", nil)
}

func (h *ArticleHandler) Delete(c *gin.Context) {
	userID := c.GetInt64("userID")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	err = h.uc.Delete(userID, id)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusOK, "Article deleted", nil)
}
