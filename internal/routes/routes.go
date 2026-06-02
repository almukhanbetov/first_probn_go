package routes

import (
	"github.com/gin-gonic/gin"
	"probn-api/internal/handlers"
)

func Setup(router *gin.Engine, shporHandler *handlers.ShporHandler) {
	router.GET("/shpors", shporHandler.GetAll)
}
