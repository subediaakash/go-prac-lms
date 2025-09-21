package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/subediaakash/lms/internals/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	JWTSecret []byte
	Db        *gorm.DB
}

// Helper function to convert role string to UserRole
func parseRole(roleStr string) (models.UserRole, error) {
	switch strings.ToUpper(roleStr) {
	case "ADMIN":
		return models.ADMIN, nil
	case "STUDENT":
		return models.STUDENT, nil
	case "TEACHER":
		return models.TEACHER, nil
	default:
		return models.STUDENT, errors.New("invalid role")
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		Role     string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userRole, err := parseRole(req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role. Must be one of: ADMIN, STUDENT, TEACHER"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	user := models.User{
		Email:    req.Email,
		Username: req.Username,
		Password: string(hash),
		Role:     userRole,
	}

	if err := h.Db.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email or username already exists"})
		return
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    int(user.Role), // Explicitly convert to int
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(h.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"token":   tokenString,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"role":     getRoleString(user.Role),
		},
	})
}

func getRoleString(role models.UserRole) string {
	switch role {
	case models.ADMIN:
		return "ADMIN"
	case models.STUDENT:
		return "STUDENT"
	case models.TEACHER:
		return "TEACHER"
	default:
		return "UNKNOWN"
	}
}
