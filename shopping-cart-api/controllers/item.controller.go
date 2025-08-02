package controllers

import (
	"net/http"
	"shopping-cart-api/database"
	"shopping-cart-api/models"

	"github.com/gin-gonic/gin"
)

// POST /items
func CreateItem(c *gin.Context) {
	var itemInput struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&itemInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item := models.Item{Name: itemInput.Name}
	database.DB.Create(&item)

	c.JSON(http.StatusCreated, item)
}

// GET /items
func GetItems(c *gin.Context) {
	var items []models.Item
	database.DB.Find(&items)
	c.JSON(http.StatusOK, items)
}