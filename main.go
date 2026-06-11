package main

import (
	"UrlShorterGo/db"
	"UrlShorterGo/models"
	"UrlShorterGo/routes"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()

	if err != nil {
		log.Fatal(".env fayli tapilmadi!")
	}
	log.Println("DB_USER:", os.Getenv("DB_USER"))

	log.Println("DB_NAME:", os.Getenv("DB_NAME"))

	db.Connect()

	db.DB.AutoMigrate(&models.Link{})

	r := routes.SetupRoutes()

	r.Run(":8080")

}
