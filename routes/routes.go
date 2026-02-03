package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(engine *gin.Engine) {
	router := engine.Group("/v1")
	RegisterCats(router)
}
