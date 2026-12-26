package databases

import (
	"fmt"
	"katalion-project/models"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Gagal membaca file .env:", err)
    }

    dsn := fmt.Sprintf(
        "host=%s user=%s password=%s port=%s dbname=%s sslmode=disable TimeZone=Asia/Jakarta",
        os.Getenv("DB_HOST"),
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_NAME"),
    )

    database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

    if err != nil {
        log.Fatal("Gagal koneksi database:", err)
    }

    err = database.AutoMigrate(&models.User{}, &models.WebProfile{},
                            &models.Dokumentasi{}, &models.Konsultasi{}, 
                            &models.Keluhan{}, &models.PaketKonsultasi{}, 
                            &models.PaketTerapi{}, &models.Tes{})
	if err != nil {
		log.Fatal("gagal migrate database : ", err)
	}

    DB = database

    log.Println("Koneksi PostgreSQL berhasil")
}