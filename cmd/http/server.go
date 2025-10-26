package http

import (
	"context"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"payments/app"
	"payments/cmd/http/middlewares"
	"payments/config"
	"payments/internal/adapter/locale"
	"payments/internal/adapter/registry"
	_ "payments/pkg/validator"
)

type Server struct {
	l            locale.ILocale
	service      config.Service
	swagger      config.Swagger
	config       config.Http
	handlers     *app.HttpHandlers
	repositories *app.Repositories
	engine       *gin.Engine
	server       *http.Server
}

func NewServer(registry registry.IRegistry, locale locale.ILocale, handlers *app.HttpHandlers, repositories *app.Repositories) IHttpServer {
	client := new(Server)
	registry.Parse(&client.service)
	registry.Parse(&client.swagger)
	registry.Parse(&client.config)

	client.l = locale
	client.handlers = handlers
	client.repositories = repositories
	client.engine = gin.Default()

	return client
}

func (s *Server) Engine() *gin.Engine {
	return s.engine
}

func (s *Server) Init() {
	err := s.engine.SetTrustedProxies([]string{trustedProxy})
	if err != nil {
		log.Panicf("[http] set trusted proxy failed: %s\n", err.Error())
	}

	// gin env
	if s.service.Debug == false {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// set middleware
	s.engine.Use(
		gin.Logger(), gin.Recovery(), middlewares.Cors(),
		gin.CustomRecovery(middlewares.ErrorHandler),
	)
}

func (s *Server) Start() {
	s.server = &http.Server{
		Addr:    fmt.Sprintf("%s:%s", s.config.Host, s.config.Port),
		Handler: s.engine,
	}

	fmt.Printf("\n\n[http] service started on port %s\n", s.config.Port)

	go func() {
		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Panicf("[http] failed to start service: %s\n", err.Error())
		}
	}()
}

func (s *Server) Stop(ctx context.Context) {
	if err := s.server.Shutdown(ctx); err != nil {
		log.Printf("[http] server shutdown err: %s", err)
	}

	if !s.service.Debug {
		select {
		case <-ctx.Done():
			log.Printf("[http] timeout of 5 seconds")
		}
	}

	log.Printf("[http] server stopped succesfully")
}
