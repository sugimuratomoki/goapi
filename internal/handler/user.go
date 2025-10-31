package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"ichiyoshi.co.jp/api/internal/service"
)


type UserHandler struct { 
	service *service.UserService
}

func (h *UserHandler) GetUser(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	user, err := h.service.GetUser(id)
	if err != nil {
		return c.NoContent(http.StatusNotFound)
	}

	return c.JSON(http.StatusOK, user)
}

func NewUserHandler(service *service.UserService) (*UserHandler, error) { return &UserHandler{service: service}, nil }
