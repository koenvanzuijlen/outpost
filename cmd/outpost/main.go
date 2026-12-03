// Command outpost runs the Outpost game-tracking server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	_ "time/tzdata"

	"github.com/adhocore/gronx"
	"github.com/koenvanzuijlen/outpost/internal/database"
	"github.com/koenvanzuijlen/outpost/internal/igdb"
	"github.com/koenvanzuijlen/outpost/internal/server"
)

// version is the release version of Outpost, for example "1.0.0". The build sets it with
// -ldflags "-X main.version=…". A build without that flag reports "dev".
var version = "dev"

// defaultRefreshSchedule is the cron expression of the IGDB refresh when IGDB_REFRESH_SCHEDULE is not set: every day at
// 04:00 in the server time zone.
const defaultRefreshSchedule = "0 4 * * *"

// main runs the server. With the argument "healthcheck", main checks a running server instead and exits with 1 if the
// server is not healthy.
func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := runHealthcheck(); err != nil {
			fmt.Fprintln(os.Stderr, "Healthcheck failed:", err)
			os.Exit(1)
		}
		return
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	if err := run(logger); err != nil {
		logger.Error("Fatal error", "error", err)
		os.Exit(1)
	}
}

// run starts the Outpost server and handles graceful shutdown.
func run(logger *slog.Logger) error {
	logger.Info("Starting Outpost", "version", version)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbPath := envOrDefault("DATABASE_PATH", "outpost.db")
	store, err := database.Open(ctx, logger, dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() {
		_ = store.Close()
	}()

	clientID, ok := os.LookupEnv("TWITCH_CLIENT_ID")
	if !ok || clientID == "" {
		return errors.New("TWITCH_CLIENT_ID is required (see .env.example)")
	}
	clientSecret, ok := os.LookupEnv("TWITCH_CLIENT_SECRET")
	if !ok || clientSecret == "" {
		return errors.New("TWITCH_CLIENT_SECRET is required (see .env.example)")
	}
	client := igdb.New(clientID, clientSecret)

	secureCookies, err := envBool("SECURE_COOKIES", false)
	if err != nil {
		return err
	}

	refreshSchedule, refreshEnabled, err := parseRefreshSchedule(
		envOrDefault("IGDB_REFRESH_SCHEDULE", defaultRefreshSchedule),
	)
	if err != nil {
		return err
	}

	app := server.New(logger, store, client, server.Config{
		Version:       version,
		SecureCookies: secureCookies,
	})

	refreshCtx, cancelRefresh := context.WithCancel(ctx)
	var refresh sync.WaitGroup
	defer func() {
		cancelRefresh()
		refresh.Wait()
	}()
	if refreshEnabled {
		refresh.Go(func() {
			app.RunCatalogRefresh(refreshCtx, refreshSchedule)
		})
	} else {
		logger.Info("Game data refresh is off")
	}

	port := envOrDefault("PORT", "8080")
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	logger.Info("Server listening", "addr", ln.Addr())

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen: %w", err)
		}
	case <-ctx.Done():
		logger.Info("Server shutting down")
		// Shutdown the server with a timeout for ongoing requests.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
	}
	return nil
}

// envOrDefault returns the value of the environment variable specified by key, or the provided defaultValue if the
// environment variable is not set.
func envOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// envBool returns the environment variable key as a boolean, or defaultValue if the variable is not set.
// It accepts the values of strconv.ParseBool, such as true, false, 1 and 0.
// Returns an error if the value is not a boolean.
func envBool(key string, defaultValue bool) (bool, error) {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue, nil
	}

	b, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false: %w", key, err)
	}
	return b, nil
}

// parseRefreshSchedule returns the cron expression of the IGDB refresh from value, without leading and trailing spaces.
// It reports enabled false for the value "off". Returns an error if value is not a cron expression that gronx accepts.
func parseRefreshSchedule(value string) (schedule string, enabled bool, err error) {
	value = strings.TrimSpace(value)
	if value == "off" {
		return "", false, nil
	}
	if !gronx.IsValid(value) {
		return "", false, fmt.Errorf("IGDB_REFRESH_SCHEDULE must be a cron expression or \"off\", got %q", value)
	}
	return value, true, nil
}
