package routes

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	swagger "github.com/swaggo/gin-swagger"
	"payments/assets/docs" // the custom path of the generated swagger files
	"payments/config"
)

func SwaggerRoute(r *gin.RouterGroup, conf *config.Swagger) {
	if conf.Enable == false {
		return
	}

	docs.SwaggerInfo.Title = conf.Title
	docs.SwaggerInfo.Description = conf.Description
	docs.SwaggerInfo.Version = conf.Version
	docs.SwaggerInfo.Schemes = []string{conf.Schemes}
	docs.SwaggerInfo.Host = conf.Host

	r.GET("swagger/*any", swagger.WrapHandler(swaggerFiles.Handler, swagger.DefaultModelsExpandDepth(-1)))
}
