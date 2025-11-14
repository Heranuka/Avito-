package main

import (
	"avito_task/internal/components"
	"avito_task/internal/config"
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	logger := components.SetupLogger("local")

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Error("load config failed", "err", err)
		os.Exit(1)
	}

	appCtx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	comps, err := components.InitComponents(appCtx, &wg, cfg, logger)
	if err != nil {
		logger.Error("could not init components", "err", err)
		os.Exit(1)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := comps.HttpServer.Run(appCtx); err != nil {
			logger.Error("http server failed", "err", err)
		}
		logger.Info("http server stopped")
	}()

	quitChan := make(chan os.Signal, 1)
	signal.Notify(quitChan, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quitChan

	cancel()
	logger.Info("captured signal, initiating shutdown", "signal", sig.String())

	wg.Wait()

	logger.Info("shutting down the services...")
	comps.ShutdownAll()

	logger.Info("all components stopped. giving system a moment to flush logs...")
	logger.Info("gracefully shutting down the servers")
}
