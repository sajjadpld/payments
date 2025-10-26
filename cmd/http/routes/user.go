package routes

import (
	"github.com/gin-gonic/gin"
	"payments/internal/driver/http"
)

func UserRoutes(r *gin.RouterGroup, h http.IUserHandler) {
	user := r.Group("users")
	{
		user.POST("", h.CreateUser)
	}
}
