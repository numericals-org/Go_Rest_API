package main

import (
	"rest-api/controllers"
	"rest-api/db"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	client := db.GetMongoClient()

	collection := client.Database("testdb").Collection("users")
	uc := controllers.NewUserController(collection)

	router.GET("/user/:id", uc.GetUser)
	router.POST("/user", uc.CreateUser)
	router.DELETE("/user/:id", uc.DeleteUser)

	router.Run("localhost:8000")
}
