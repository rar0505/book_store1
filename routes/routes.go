package routes

import (
	"book_store/handlers"
	"book_store/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	r.GET("/books", handlers.GetBooks)
	r.POST("/books", handlers.CreateBook)

	authorized := r.Group("/")
	authorized.Use(middleware.AuthMiddleware())
	{
		authorized.GET("/books/favorites", handlers.GetFavoriteBooks)
		authorized.PUT("/books/:bookId/favorites", handlers.AddToFavorites)
		authorized.DELETE("/books/:bookId/favorites", handlers.RemoveFromFavorites)
	}
}
