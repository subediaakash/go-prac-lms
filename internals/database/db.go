package db

import (
	"fmt"
	"log"

	"github.com/subediaakash/lms/internals/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		"localhost", // The host is "localhost" because your Go app is outside the Docker network.
		"go_lms_db", // POSTGRES_USER from your docker-compose.yml
		"go_lms_db", // POSTGRES_PASSWORD from your docker-compose.yml
		"go_lms_db", // POSTGRES_DB from your docker-compose.yml
		"5432",      // The exposed port
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	DB.AutoMigrate(&models.User{}, &models.Course{}, &models.Enrollment{}, &models.Assignment{}, &models.Submission{})
	fmt.Println("Database connection established")
}
