package routes

import (
	"github.com/gin-gonic/gin"

	"markdown-notes/internal/controllers"
	"markdown-notes/internal/middleware"
)

func RegisterRoutes(r *gin.Engine) {

	// Health check
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Markdown Notes API running",
		})
	})

	api := r.Group("/api")
	{
		api.POST("/register", controllers.Register)
		api.POST("/login", controllers.Login)
	}

	notes := api.Group("/notes")
	notes.Use(middleware.JWTAuthMiddleware())
	{
		notes.POST("", controllers.CreateNote)
		notes.GET("", controllers.GetNotes)
	}

}
