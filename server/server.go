package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
)

// Options configures the HTTP server.
type Options struct {
	Port                                                                        int
	ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout, ShutdownTimeout time.Duration
}

var notifySignal = signal.Notify
var stopSignal = signal.Stop
var serverShutdown = func(server *http.Server, ctx context.Context) error {
	return server.Shutdown(ctx)
}

// Start starts the http server and shuts it down gracefully on SIGINT or SIGTERM.
func Start(handler http.Handler, opts Options) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", opts.Port),
		Handler:           handler,
		ReadHeaderTimeout: opts.ReadHeaderTimeout,
		ReadTimeout:       opts.ReadTimeout,
		WriteTimeout:      opts.WriteTimeout,
		IdleTimeout:       opts.IdleTimeout,
	}

	sig := make(chan os.Signal, 1)
	notifySignal(sig, os.Interrupt, syscall.SIGTERM)
	defer stopSignal(sig)

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	case s := <-sig:
		log.Info().Str("signal", s.String()).Dur("timeout", opts.ShutdownTimeout).Msg("Shutting down")
		ctx, cancel := context.WithTimeout(context.Background(), opts.ShutdownTimeout)
		defer cancel()
		err := serverShutdown(srv, ctx)
		switch {
		case err == nil:
			<-serveErr
			return nil
		case errors.Is(err, context.DeadlineExceeded):
			log.Warn().Msg("Graceful shutdown timed out; closing remaining connections")
			srv.Close()
			return nil
		default:
			srv.Close()
			return err
		}
	}
}
