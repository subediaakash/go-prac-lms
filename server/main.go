package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	db "github.com/subediaakash/lms/internals/database"
	"github.com/subediaakash/lms/internals/route"
)

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	db.Connect()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	route.AuthRoute(r, db.DB, []byte(os.Getenv("JWT_SECRET")))

	route.CourseRoute(r, db.DB, []byte(os.Getenv("JWT_SECRET")))

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
