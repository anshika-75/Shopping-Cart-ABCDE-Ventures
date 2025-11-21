package routes

import (
	"backend/controllers"
	"fmt"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		// User routes
		api.POST("/signup", controllers.Signup)
		api.POST("/login", controllers.Login)

		// Item routes
		api.POST("/items", controllers.AddItem)

		// Cart routes
		api.POST("/cart/add", controllers.AddToCart)
		api.GET("/cart/:user_id", controllers.GetCart)
		api.POST("/checkout", controllers.Checkout)
		router.POST("/users/:user_id/checkout", controllers.Checkout)
		router.GET("/users/:user_id/orders", controllers.GetOrdersByUser)

		// You can print registered routes for debugging (optional)
		for _, route := range router.Routes() {
			fmt.Println(route.Method, route.Path)
		}
	}
}
