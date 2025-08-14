package main

import (
	"github.com/gin-gonic/gin"
	"golang-todo/internal/config"
	"golang-todo/internal/database"
	"golang-todo/internal/handlers"
	"golang-todo/internal/middleware"
	"golang-todo/internal/models"
	"log"
	"net/http"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {

	config.LoadConfig()

	database.Connect()

	if err := database.DB.AutoMigrate(&models.User{}, &models.Todo{}); err != nil {
		log.Fatal(err)
	}

	router := gin.Default()

	public := router.Group("/api")
	{
		// Simple health check endpoint
		public.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "API is running"})
		})

		auth := public.Group("/auth")
		{
			auth.POST("/login", handlers.Login)
			auth.POST("/register", handlers.Register)
		}

		todo := public.Group("/todo")
		todo.Use(middleware.JWTAuthMiddleware())
		{
			todo.POST("/", handlers.CreateTodo)
			todo.GET("/", handlers.GetAllTodo)
			todo.GET("/:todoID", handlers.GetTodo)
			todo.DELETE("/:todoID", handlers.DeleteTodo)
			todo.PUT("/", handlers.UpdateTodo)
		}
	}

	log.Println("Starting server on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
