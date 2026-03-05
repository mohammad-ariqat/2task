package main

import (
	"github.com/gin-gonic/gin"
	"github.com/mohammad_ariqat/go-rest-api/internal"
	"github.com/mohammad_ariqat/go-rest-api/internal/middleware"
)

func main() {

	userController := internal.InitializeUserController()

	r := gin.Default()

	r.POST("/login", userController.Login)
	r.POST("/users", userController.Register)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/logout", userController.Logout)        //for this i just throw a statusok responce
		protected.GET("/users/me", userController.GetMe)        // own profile
		protected.GET("/users/:id", userController.GetUserByID) // self or admin
		protected.GET("/users", userController.GetAllUsers)     // admin only
	}

	// Listen on :8080
	r.Run(":8080")
}
