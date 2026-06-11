package models

import (
	"time"

	"gorm.io/gorm"
)

type Link struct {
	gorm.Model
	OriginalURL string    `json:"orginalUrl"`
	ShortCode   string    `json:"shortUrl" gorm:"unique"`
	CreatAt     time.Time `json:"creatAt"`
}

type CreateLinkRequest struct {
	URL        string `json:"url" binding:"required,url"`
	CustomCode string `json:"customCode" binding:"omitempty,alphanum,min=3,max=20"`
}
