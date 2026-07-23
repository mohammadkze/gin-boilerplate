package http

import (
	"net/http"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	uc domain.UserUseCase
}

func NewUserHandler(uc domain.UserUseCase) *UserHandler {
	return &UserHandler{uc: uc}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request")
		return
	}

	user, token, err := h.uc.Login(req.Email, req.Password)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusOK, "Login successful", gin.H{
		"user":  user,
		"token": token,
	})
}

func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request")
		return
	}

	user, err := h.uc.Register(req.Name, req.Email, req.Password)
	if err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusCreated, "Registration successful", user)
}

func (h *UserHandler) Logout(c *gin.Context) {
	userID := c.GetInt64("userID")
	if err := h.uc.Logout(userID); err != nil {
		HandleError(c, err)
		return
	}

	Success(c, http.StatusOK, "Logged out successfully", nil)
}
