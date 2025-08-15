package main

import (
	"context"
	"database/sql"
	"eventsourcing-ledger/internal/application/handlers"
	"eventsourcing-ledger/internal/application/services"
	"eventsourcing-ledger/internal/config"
	"eventsourcing-ledger/internal/infrastructure/database"
	"eventsourcing-ledger/internal/infrastructure/eventbus"
	"eventsourcing-ledger/internal/infrastructure/eventstore"
	httpHandlers "eventsourcing-ledger/internal/ports/http"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func main() {
	fx.New(
		fx.Provide(
			config.Load,
			NewLogger,
			database.NewPostgresConnection,
			eventstore.NewPostgresEventStore,
			eventbus.NewInMemoryEventBus,
			services.NewOrderService,
			services.NewAccountService,
			handlers.NewTradingHandler,
			httpHandlers.NewHTTPHandlers,
			NewGinEngine,
		),
		fx.Invoke(
			RegisterEventHandlers,
			StartEventBus,
			SetupRoutes,
			StartServer,
		),
		fx.Options(
			fx.StartTimeout(0),
			fx.StopTimeout(0),
		),
	).Run()
}

func NewLogger(cfg *config.Config) (*zap.Logger, error) {
	var logger *zap.Logger
	var err error

	if cfg.Logger.Level == "development" {
		logger, err = zap.NewDevelopment()
	} else {
		config := zap.NewProductionConfig()
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
		
		switch cfg.Logger.Level {
		case "debug":
			config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		case "warn":
			config.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
		case "error":
			config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
		}
		
		logger, err = config.Build()
	}

	if err != nil {
		return nil, err
	}

	return logger, nil
}

func NewGinEngine(cfg *config.Config) *gin.Engine {
	if cfg.Logger.Level == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	
	router := gin.Default()
	
	router.Use(gin.Recovery())
	router.Use(func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.Next()
	})
	
	return router
}

func RegisterEventHandlers(
	eventBus eventbus.EventBus,
	tradingHandler *handlers.TradingHandler,
) {
	eventBus.Subscribe(tradingHandler)
}

func StartEventBus(
	lc fx.Lifecycle,
	eventBus eventbus.EventBus,
	logger *zap.Logger,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting Event Bus")
			return eventBus.Start(ctx)
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Stopping Event Bus")
			return eventBus.Stop()
		},
	})
}

func SetupRoutes(
	router *gin.Engine,
	httpHandlers *httpHandlers.HTTPHandlers,
) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "eventsourcing-ledger",
		})
	})
	
	httpHandlers.SetupRoutes(router)
}

func StartServer(
	lc fx.Lifecycle,
	router *gin.Engine,
	cfg *config.Config,
	logger *zap.Logger,
) {
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				logger.Info("Starting HTTP server", zap.String("port", cfg.Server.Port))
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Fatal("Failed to start server", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Stopping HTTP server")
			return srv.Shutdown(ctx)
		},
	})
}