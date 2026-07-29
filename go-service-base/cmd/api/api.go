package main

import (
	"fmt"

	"github.com/passadocar/go-service-base/cfg"
	"github.com/passadocar/go-service-base/internal/runtime"
	"github.com/passadocar/go-service-base/internal/server"
)

func main() {
	config := cfg.Env()
	rt := runtime.New()
	serv := server.New(rt)

	done := make(chan bool, 1)

	go func() {
		if err := serv.Listen(fmt.Sprintf(":%s", config.ServerPort)); err != nil {
			panic(fmt.Sprintf("http server error: %s", err))
		}
	}()

	go runtime.GracefulShutdown(serv.ShutdownWithContext, done)

	<-done
	rt.Logger.Info().Msg("Graceful shutdown complete.")
}
