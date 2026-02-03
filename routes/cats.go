package routes

import (
	"go-gin-gorm/database"
	"go-gin-gorm/utils"

	"github.com/gin-gonic/gin"
)

func RegisterCats(router *gin.RouterGroup) {
	cats := router.Group("/cats")
	cats.GET("", getCats)
	cats.POST("", createCat)
	cats.GET("/:id", ensureIdParam(), getCatByID)
	cats.PUT("/:id", ensureIdParam(), updateCat)
	cats.DELETE("/:id", ensureIdParam(), deleteCat)
}

func ensureIdParam() gin.HandlerFunc {
	return func(c *gin.Context) {
		var err error
		var id uint
		if id, err = utils.StrToUint(c.Param("id")); err != nil {
			c.JSON(400, gin.H{"error": "Invalid ID"})
			c.Abort()
			return
		}
		c.Set("id", id)
	}
}

func createCat(c *gin.Context) {
	var cat database.Cat
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := database.CreateCat(database.DB, &cat); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, cat)
}

func getCats(c *gin.Context) {
	var err error
	var cats []database.Cat
	if cats, err = database.GetCats(database.DB); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, cats)
}

func getCatByID(c *gin.Context) {
	var id = c.GetUint("id")

	var err error
	var cat *database.Cat
	if cat, err = database.GetCatByID(database.DB, id); err != nil {
		c.JSON(404, gin.H{"error": "Cat not found"})
		return
	}
	c.JSON(200, cat)
}

func updateCat(c *gin.Context) {
	var id = c.GetUint("id")

	var cat *database.Cat
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := database.UpdateCat(database.DB, id, cat); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, cat)
}

func deleteCat(c *gin.Context) {
	var id = c.GetUint("id")

	if err := database.DeleteCat(database.DB, id); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(204, nil)
}
