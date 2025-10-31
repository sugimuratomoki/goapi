package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"ichiyoshi.co.jp/api/internal/service"
)

type UserHandler struct { 
	service *service.UserService
 }

func (h *UserHandler) GetUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	user, err := h.service.GetUser(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func NewUserHandler(service *service.UserService) (*UserHandler, error) { return &UserHandler{service: service}, nil }
