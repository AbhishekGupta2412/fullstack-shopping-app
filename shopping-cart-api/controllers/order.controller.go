package controllers

import (
	"net/http"
	"shopping-cart-api/database"
	"shopping-cart-api/models"

	"github.com/gin-gonic/gin"
)

// POST /orders - Converts the cart to an order
func CreateOrder(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Find the user's cart with its items
	var cart models.Cart
	if err := database.DB.Preload("Items").Where("user_id = ?", userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found or is empty"})
		return
	}
	
	if len(cart.Items) == 0 {
	    c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot create order from an empty cart"})
	    return
	}

	// Create the order
	order := models.Order{
		UserID: cart.UserID,
		Items:  cart.Items,
	}

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// Clear the cart
	database.DB.Model(&cart).Association("Items").Clear()

	c.JSON(http.StatusCreated, gin.H{"message": "Order successful", "order_id": order.ID})
}

// GET /orders - List all of a user's orders
func GetOrders(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var orders []models.Order
	database.DB.Preload("Items").Where("user_id = ?", userID).Find(&orders)

	c.JSON(http.StatusOK, orders)
}