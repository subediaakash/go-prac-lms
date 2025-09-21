package route

import (
	"github.com/gin-gonic/gin"
	"github.com/subediaakash/lms/internals/handlers/courses"
	"github.com/subediaakash/lms/internals/middleware"
	"gorm.io/gorm"
)

func CourseRoute(r *gin.Engine, db *gorm.DB, secret []byte) {
	courseHandler := &courses.CourseHandler{
		Db: db,
	}

	courseGroup := r.Group("/course")
	{
		courseGroup.POST("/create", middleware.AuthMiddleware(), courseHandler.CreateCourse)
		courseGroup.GET("/all", middleware.AuthMiddleware(), courseHandler.GetAllCourses)
		courseGroup.GET(":id", middleware.AuthMiddleware(), courseHandler.GetCourseByID)
		courseGroup.DELETE(":id", middleware.AuthMiddleware(), courseHandler.DeleteCourse)
	}
}
