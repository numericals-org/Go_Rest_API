package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"rest-api/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserController struct {
	controller *mongo.Collection
}

func NewUserController(c *mongo.Collection) *UserController {
	return &UserController{c}
}

func (uc UserController) GetUser(c *gin.Context) {
	id := c.Param("id")

	oid, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	u := models.User{}

	if err := uc.controller.FindOne(context.Background(), bson.M{"_id": oid}).Decode(&u); err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, u)
}

func (uc UserController) CreateUser(c *gin.Context) {
	u := models.User{}

	json.NewDecoder(c.Request.Body).Decode(&u)

	u.Id = primitive.NewObjectID()

	result, err := uc.controller.InsertOne(context.Background(), u)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusCreated, result)
}

func (uc UserController) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	ObjectID, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	filter := bson.M{"_id": ObjectID}

	result, err := uc.controller.DeleteOne(context.Background(), filter)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusGone, result)
}
