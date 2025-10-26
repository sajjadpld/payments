package routes

import (
	"github.com/gin-gonic/gin"
	"payments/internal/driver/http"
)

func TransferRoutes(r *gin.RouterGroup, h http.ITransferHandler) {
	transfer := r.Group("transfers")
	{
		transfer.POST("", h.Transfer)
	}
}
