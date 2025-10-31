package routes

import (
	"github.com/gin-gonic/gin"
	"ichiyoshi.co.jp/api/internal/handler"
)

func SetupRouter(
	userHandler *handler.UserHandler,
) (*gin.Engine, error) {
	
	router := gin.Default()

	v1 := router.Group("/v1")
	{
		users := v1.Group("/users")
		{
			users.GET("/:id", userHandler.GetUser)
		}
	}

	return router, nil
}