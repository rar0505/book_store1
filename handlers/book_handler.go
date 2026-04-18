package handlers

import (
	"net/http"

	"book_store/config"
	"book_store/models"

	"github.com/gin-gonic/gin"
)

type BookInput struct {
	Title  string `json:"title"`
	Author string `json:"author"`
}

func CreateBook(c *gin.Context) {
	var input BookInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	book := models.Book{
		Title:  input.Title,
		Author: input.Author,
	}

	if err := config.DB.Create(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create book"})
		return
	}

	c.JSON(http.StatusCreated, book)
}

func GetBooks(c *gin.Context) {
	var books []models.Book

	if err := config.DB.Find(&books).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not get books"})
		return
	}

	c.JSON(http.StatusOK, books)
}
