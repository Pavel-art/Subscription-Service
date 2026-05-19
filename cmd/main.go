package main

import (
	"SubscriptionService/configs"
	"SubscriptionService/internal/api"
	"SubscriptionService/internal/api/middleware"
	"SubscriptionService/internal/application/services"
	"SubscriptionService/internal/persistence"
	"SubscriptionService/pkg/closer"
	"SubscriptionService/pkg/db"
	"SubscriptionService/pkg/logger"
	"SubscriptionService/pkg/migrate"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	zerologgin "github.com/go-mods/zerolog-gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	configs.Init()
	dbConfig := configs.NewDataBaseConfig()
	logConfig := configs.NewLogConfig()
	serverConfig := configs.NewServerConfig()

	customLogger := logger.NewLogger(logConfig)
	shutdown := closer.New(customLogger)

	gin.SetMode(gin.ReleaseMode)
	app := gin.New()
	app.Use(zerologgin.LoggerWithOptions(&zerologgin.Options{
		Name:   "server",
		Logger: customLogger,
	}))
	app.Use(gin.Recovery())
	app.Use(middleware.CORS())
	app.Use(middleware.RateLimit(50, 100))

	if err := migrate.Up(dbConfig.Url, customLogger); err != nil {
		customLogger.Warn().Err(err).Msg("migrations failed (continuing anyway, tables may already exist)")
	}

	pool, err := db.NewPGXPool(ctx, dbConfig.Url, customLogger)
	if err != nil {
		log.Fatalf("failed to create db pool: %v", err)
	}
	registerPoolCloser(shutdown, pool)

	subRepo := persistence.NewSubRepository(pool)
	subService := services.NewSubService(subRepo, customLogger)

	api.NewHandler(app, subService, customLogger)
	api.RegisterSwagger(app)

	addr := serverConfig.Port
	if addr == "" {
		addr = "8081"
	}
	if !strings.HasPrefix(addr, ":") {
		addr = ":" + addr
	}

	server := &http.Server{
		Addr:    addr,
		Handler: app,
	}
	registerHTTPServerCloser(shutdown, server)

	customLogger.Info().Str("addr", addr).Msg("server starting")

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			customLogger.Fatal().Err(err).Msg("server listen failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	customLogger.Info().Str("signal", sig.String()).Msg("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := shutdown.Close(shutdownCtx); err != nil {
		os.Exit(1)
	}
}

func registerPoolCloser(c *closer.Closer, pool *pgxpool.Pool) {
	c.Add("postgresql pool", func(ctx context.Context) error {
		pool.Close()
		return nil
	})
}

func registerHTTPServerCloser(c *closer.Closer, server *http.Server) {
	c.Add("http server", func(ctx context.Context) error {
		return server.Shutdown(ctx)
	})
}
