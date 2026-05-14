package handler

import (
	"hello_world/internal/service"

	"github.com/gin-gonic/gin"
	"net/http"
)

type AuthHandler struct {
	Service *service.AuthService
}

func NewAuthHandler(s *service.AuthService) *AuthHandler {
	return &AuthHandler{Service: s}
}

func (h *AuthHandler) GetAuths(c *gin.Context) {
	auths, _ := h.Service.GetAuths()
	c.JSON(http.StatusOK, auths)
}
