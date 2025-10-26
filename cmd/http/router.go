package http

import (
	"payments/cmd/http/middlewares"
	"payments/cmd/http/routes"
)

func (s *Server) SetRoutes() {
	service := s.Engine()

	// general
	route := service.Group("/")
	routes.SwaggerRoute(route, &s.swagger)

	api := route.Group("api", middlewares.CheckAuth(s.l))
	{
		v1 := api.Group("/v1")
		{
			routes.UserRoutes(v1, s.handlers.UserHandler)
			routes.AccountRoutes(v1, s.handlers.AccountHandler)
			routes.TransferRoutes(v1, s.handlers.TransferHandler)
			// NOTE: set other routes as above
		}
	}
}
