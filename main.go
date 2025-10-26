package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"payments/app"
	"payments/cmd/http"
	"payments/pkg/utils"
)

type Service struct {
	service    *app.App
	httpServer http.IHttpServer
	//grpcServer http.IgRPCServer
}

func main() {
	service := newService()
	service.start()
}

func newService() *Service {
	return &Service{}
}

func (a *Service) start() {
	utils.Preload()
	fmt.Printf("\n[service] starting...\n")

	a.service = app.New() // dependency injection
	a.service.Init()

	a.httpServer = http.NewServer(
		a.service.GetRegistry(),
		a.service.GetLocale(),
		a.service.GetHttpHandlers(),
		a.service.GetRepositories(),
	)
	a.httpServer.Init()
	a.httpServer.SetRoutes()
	a.httpServer.Start()

	// NOTE: init the gRPC server here

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)
	<-ch

	a.stop()
}

func (a *Service) stop() {
	fmt.Printf("\n[service] shutting down...\n")
	defer fmt.Printf("\n[service] shutdown successfully\n")

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(a.service.GetConfig().StopTimeout)*time.Second)
	defer cancel()

	// don't change stop() priority. it blocks new requests while finishing current ones
	a.httpServer.Stop(ctx)
	a.service.GetDB().Stop()
	a.service.GetCache().Stop(ctx)
	a.service.GetLedger().Stop()
}
