// gvos-console BFF (FR-PLAT-001): single-process assembly point.
// conf → store → services → mux → serve. See AGENTS.md for the
// hard constraints this binary must keep (no core DB writes, no
// key to browser, no billing logic duplication).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/conf"
	"github.com/gvos-io/gvos-console/api/internal/server"
)

func main() {
	cfg, err := conf.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	app, err := server.New(cfg)
	if err != nil {
		log.Fatalf("server: %v", err)
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("gvos-console-api listening on %s (core=%s)", cfg.HTTPAddr, cfg.CoreBaseURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	// Graceful shutdown: finish in-flight audits/proxies on SIGINT/SIGTERM.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	app.Close()
}

var _ = os.Exit // keep os import for future use
