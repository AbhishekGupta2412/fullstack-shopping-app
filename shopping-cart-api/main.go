package main

import (
	"shopping-cart-api/controllers"
	"shopping-cart-api/database"
	"shopping-cart-api/middlewares"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Database
	database.ConnectDatabase()

	// Initialize Router
	r := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// Public routes
	public := r.Group("/")
	{
		public.POST("/users", controllers.CreateUser) // Creates a new User
		public.POST("/users/login", controllers.Login) // Login for existing user
		public.POST("/items", controllers.CreateItem) // Creates an Item
		public.GET("/items", controllers.GetItems)     // List all items
	}

	// Protected routes
	protected := r.Group("/")
	protected.Use(middlewares.AuthMiddleware())
	{
		// Cart routes
		protected.POST("/carts", controllers.AddToCart) // Adds Items to the cart
		protected.GET("/carts", controllers.GetCart)    // Get user's cart

		// Order routes
		protected.POST("/orders", controllers.CreateOrder) // Convert cart to an order
		protected.GET("/orders", controllers.GetOrders)    // List user's orders
	}

	// Admin routes (optional, for listing all users/orders)
	admin := r.Group("/")
	admin.Use(middlewares.AuthMiddleware()) // Can be a different middleware for admin roles
	{
		admin.GET("/users", controllers.GetUsers)   // List all users
		admin.GET("/all-orders", controllers.GetOrders) // List all orders (re-using for simplicity)
	}

	// Run server
	r.Run(":8080")
}