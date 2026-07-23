package http

import (
	"net/http"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	uc domain.AuthUseCase
}

func NewAuthHandler(uc domain.AuthUseCase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request")
		return
	}

	token, err := h.uc.Refresh(req.RefreshToken)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusOK, "Token refreshed", token)
}
