package handlers

import (
	"net/http"
	"strconv"

	"book_store/config"
	"book_store/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AddToFavorites(c *gin.Context) {
	bookIDParam := c.Param("bookId")
	bookID64, err := strconv.ParseUint(bookIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book id"})
		return
	}
	bookID := uint(bookID64)

	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in token"})
		return
	}
	userID := userIDValue.(uint)

	var book models.Book
	if err := config.DB.First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	var favorite models.FavoriteBook
	err = config.DB.Where("user_id = ? AND book_id = ?", userID, bookID).First(&favorite).Error

	if err == nil {
		c.JSON(http.StatusOK, gin.H{"message": "Book already in favorites"})
		return
	}

	if err != nil && err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	newFavorite := models.FavoriteBook{
		UserID: userID,
		BookID: bookID,
	}

	if err := config.DB.Create(&newFavorite).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not add to favorites"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book added to favorites"})
}

func RemoveFromFavorites(c *gin.Context) {
	bookIDParam := c.Param("bookId")
	bookID64, err := strconv.ParseUint(bookIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book id"})
		return
	}
	bookID := uint(bookID64)

	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in token"})
		return
	}
	userID := userIDValue.(uint)

	result := config.DB.Where("user_id = ? AND book_id = ?", userID, bookID).Delete(&models.FavoriteBook{})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not remove from favorites"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Favorite book not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book removed from favorites"})
}

func GetFavoriteBooks(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in token"})
		return
	}
	userID := userIDValue.(uint)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	var books []models.Book
	var total int64

	config.DB.Table("books").
		Joins("JOIN favorite_books ON favorite_books.book_id = books.id").
		Where("favorite_books.user_id = ?", userID).
		Count(&total)

	err := config.DB.Table("books").
		Joins("JOIN favorite_books ON favorite_books.book_id = books.id").
		Where("favorite_books.user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Find(&books).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not get favorite books"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"total": total,
		"data":  books,
	})
}
