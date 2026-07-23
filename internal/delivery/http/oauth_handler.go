package http

import (
	"net/http"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/mohammadkze/gin-boilerplate/internal/oauth"
	"github.com/gin-gonic/gin"
)

type OAuthHandler struct {
	provider oauth.Provider
	userUC   domain.UserUseCase
}

func NewOAuthHandler(p oauth.Provider, uuc domain.UserUseCase) *OAuthHandler {
	return &OAuthHandler{provider: p, userUC: uuc}
}

func (h *OAuthHandler) Login(c *gin.Context) {
	state := generateUniqueID()
	c.Redirect(http.StatusTemporaryRedirect, h.provider.AuthCodeURL(state))
}

func (h *OAuthHandler) Callback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		Error(c, http.StatusBadRequest, "Authorization code required")
		return
	}

	userInfo, err := h.provider.Exchange(c.Request.Context(), code)
	if err != nil {
		HandleError(c, domain.ErrUnauthorized)
		return
	}

	user, _, err := h.userUC.Login(userInfo.Email, "")
	if err != nil {
		user, err = h.userUC.Register(userInfo.Name, userInfo.Email, "")
		if err != nil {
			HandleError(c, err)
			return
		}
	}

	Success(c, http.StatusOK, "OAuth login successful", user)
}
