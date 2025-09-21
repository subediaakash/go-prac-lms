package route

import (
	"github.com/gin-gonic/gin"
	"github.com/subediaakash/lms/internals/handlers/auth"
	"gorm.io/gorm"
)

func AuthRoute(r *gin.Engine, db *gorm.DB, secret []byte) {
	authHandler := &auth.AuthHandler{
		Db:        db,
		JWTSecret: secret,
	}

	authGroup := r.Group("/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
	}
}
