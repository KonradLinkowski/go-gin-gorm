package main

import (
	"fmt"

	"go-gin-gorm/database"
	"go-gin-gorm/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Print("Hello, Gin!\n")
	database.ConnectToDatabase()
	router := gin.Default()
	routes.RegisterRoutes(router)
	router.Run("localhost:8080")
}
