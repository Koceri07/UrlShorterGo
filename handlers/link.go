package handlers

import (
	"UrlShorterGo/db"
	"UrlShorterGo/models"
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
)

func generateShortCode() string {
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := make([]byte, 6)
	for i := range code {
		code[i] = chars[rand.Intn(len(chars))]
	}
	return string(code)
}
func CreateLink(c *gin.Context) {
	var req models.CreateLinkRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	link := models.Link{
		OriginalURL: req.URL,
		ShortCode:   req.CustomCode,
	}

	if link.ShortCode == "" {
		link.ShortCode = generateShortCode()
	}

	result := db.DB.Create(&link)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
	}

	c.JSON(http.StatusCreated, link)
}

func RedirectLink(c *gin.Context) {
	code := c.Param("code")
	var link models.Link
	result := db.DB.Where("short_code = ?", code).First(&link)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Link Not Found"})
		return
	}

	c.Redirect(http.StatusMovedPermanently, link.OriginalURL)
}

func GetAllLinks(c *gin.Context) {
	var links []models.Link
	db.DB.Find(&links)
	c.JSON(http.StatusOK, links)
}

func DeleteLink(c *gin.Context) {
	code := c.Param("code")

	result := db.DB.Where("short_code = ?", code).Delete(&models.Link{})

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Link Not Found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Link Deleted"})
}
