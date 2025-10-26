package middlewares

import (
	"net/http"
	"payments/internal/adapter/locale"

	"github.com/gin-gonic/gin"
)

func CheckAuth(l locale.ILocale) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		apiKey := ctx.GetHeader("x-api-key")

		if apiKey != "sajjad_pouladvand_api_key" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, map[string]interface{}{ // todo: handle this by a responser pkg
				"error": l.Get("unauthorized"),
				"data":  nil,
			})
			return
		}

		ctx.Next()
	}
}
