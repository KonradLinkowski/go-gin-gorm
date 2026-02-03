package main

import (
	"fmt"

	"go-gin-crud/database"
	"go-gin-crud/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Print("Hello, Gin!\n")
	database.ConnectToDatabase()
	router := gin.Default()
	routes.RegisterRoutes(router)
	router.Run("localhost:8080")
}
