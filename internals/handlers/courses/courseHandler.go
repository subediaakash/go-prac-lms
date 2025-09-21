package courses

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/subediaakash/lms/internals/models"
	"gorm.io/gorm"
)

type CourseHandler struct {
	Db *gorm.DB
}

func (h *CourseHandler) CreateCourse(c *gin.Context) {
	var requestBody struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		TeacherId   int    `json:"teacherId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	course := models.Course{
		Title:       requestBody.Title,
		Description: requestBody.Description,
		TeacherID:   uint(requestBody.TeacherId),
	}

	if err := h.Db.Create(&course).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Couldn't Create course"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "course created successfully",
		"course": gin.H{
			"id":          course.ID,
			"title":       course.Title,
			"description": course.Description,
		},
	})
}

func (h *CourseHandler) GetAllCourses(c *gin.Context) {
	type CourseEmailDTO struct {
		ID           uint   `json:"id"`
		Title        string `json:"title"`
		Description  string `json:"description"`
		TeacherID    uint   `json:"teacherId"`
		TeacherEmail string `json:"teacherEmail"`
	}
	var courses []CourseEmailDTO
	if err := h.Db.Table("courses").
		Select("courses.id, courses.title, courses.description, courses.teacher_id, users.email as teacher_email").
		Joins("left join users on users.id = courses.teacher_id").
		Scan(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve courses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"courses": courses,
	})
}

func (h *CourseHandler) GetCourseByID(c *gin.Context) {
	courseID := c.Param("id")
	var course models.Course
	if err := h.Db.Preload("Teacher").First(&course, courseID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"course": gin.H{
			"id":          course.ID,
			"title":       course.Title,
			"description": course.Description,
			"teacher": gin.H{
				"id":       course.Teacher.ID,
				"username": course.Teacher.Username,
				"email":    course.Teacher.Email,
			},
		},
	})
}

func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	courseID := c.Param("id")
	if err := h.Db.Delete(&models.Course{}, courseID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete course"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Course deleted successfully"})
}
