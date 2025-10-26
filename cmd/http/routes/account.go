package routes

import (
	"github.com/gin-gonic/gin"
	"payments/internal/driver/http"
)

func AccountRoutes(r *gin.RouterGroup, h http.IAccountHandler) {
	account := r.Group("accounts")
	{
		account.POST("", h.CreateAccount)
		account.POST(":id/deposit", h.Deposit)
		account.GET(":id/balance", h.Balance)
		account.GET(":id/transactions", h.Transactions)
	}
}
