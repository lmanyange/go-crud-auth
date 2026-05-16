package main

import (
	"go-crud/controllers"
	"go-crud/initializers"
	"go-crud/migrate"
	"go-crud/middleware"

	"github.com/gin-gonic/gin"
)

const postByIDRoute = "/posts/:id"

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
	migrate.SyncDatabase()
}

func main() {
	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/", controllers.Home)
	router.POST("/signup", controllers.Signup)
	router.POST("/login", controllers.Login)
	router.GET("/validate", middleware.RequireAuth, controllers.Validate)
	router.POST("/posts", controllers.PostsCreate)
	router.GET("/posts", controllers.PostsIndex)
	router.GET(postByIDRoute, controllers.PostsShow)
	router.PUT(postByIDRoute, controllers.PostsUpdate)
	router.DELETE(postByIDRoute, controllers.PostsDelete)
	router.Run() // listens on 0.0.0.0:8080 by default
}
