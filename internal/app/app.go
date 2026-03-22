package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"time"

	"pqc-platform/internal/api/http/handlers"
	"pqc-platform/internal/api/http/middleware"
	"pqc-platform/internal/api/ws"
	"pqc-platform/internal/config"
	"pqc-platform/internal/data/db"
	"pqc-platform/internal/data/repository"
	"pqc-platform/internal/policy"
	"pqc-platform/internal/service"
	"pqc-platform/internal/simulation"
	"pqc-platform/internal/telemetry"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

type App struct {
	Config          config.Config
	Router          *gin.Engine
	Server          *http.Server
	Simulator       *simulation.Simulator
	Hub             *ws.Hub
	Redis           *redis.Client
	ShutdownTracing func(context.Context) error
	CloseDB         func()
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	shutdownTracing, err := telemetry.InitTracer(ctx, cfg.AppName, cfg.OpenTelemetryEnable)
	if err != nil {
		return nil, err
	}

	metrics := telemetry.NewMetrics()

	pool, err := db.NewPostgresPool(ctx, cfg.PostgresURL)
	if err != nil {
		return nil, err
	}

	migrationsDir := filepath.Join(".", "migrations")
	if err := db.RunMigrations(ctx, pool, migrationsDir); err != nil {
		pool.Close()
		return nil, err
	}

	var redisClient *redis.Client
	redisClient, err = db.NewRedisClient(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Printf("redis unavailable, continuing without cache: %v", err)
		redisClient = nil
	}

	bastionRepo := repository.NewBastionRepository(pool)
	sessionRepo := repository.NewSessionRepository(pool)
	tunnelRepo := repository.NewTunnelRepository(pool)
	metricsRepo := repository.NewMetricsRepository(pool)
	policyRepo := repository.NewPolicyRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)

	authService := service.NewAuthService(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL)
	bastionService := service.NewBastionService(bastionRepo, redisClient)
	sessionService := service.NewSessionService(sessionRepo, auditRepo)
	tunnelService := service.NewTunnelService(tunnelRepo)
	metricsService := service.NewMetricsService(metricsRepo, sessionRepo, tunnelRepo, metrics)
	policyEngine := policy.NewEngine()
	policyService := service.NewPolicyService(policyRepo, auditRepo, policyEngine, metrics)

	hub := ws.NewHub()
	go hub.Run()

	simulator := simulation.NewSimulator(
		cfg,
		bastionRepo,
		sessionRepo,
		tunnelRepo,
		metricsService,
		policyService,
		hub,
		metrics,
	)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(otelgin.Middleware(cfg.AppName))
	router.Use(middleware.RequestMetrics(metrics))
	router.Use(middleware.NewRateLimiter(1200).Middleware())

	router.GET("/health", handlers.Health())
	authHandler := handlers.NewAuthHandler(authService)
	router.POST("/auth/token", authHandler.IssueToken)
	router.GET(cfg.PrometheusPath, gin.WrapH(metrics.PrometheusHandler()))

	authMiddleware := middleware.AuthRequired(cfg.JWTSecret, cfg.JWTIssuer)
	optionalIdentity := middleware.OptionalIdentity()

	secured := router.Group("/")
	if cfg.RequireAuth {
		secured.Use(authMiddleware)
	}
	secured.Use(optionalIdentity)

	bastionHandler := handlers.NewBastionHandler(bastionService)
	sessionHandler := handlers.NewSessionHandler(sessionService)
	tunnelHandler := handlers.NewTunnelHandler(tunnelService)
	metricsHandler := handlers.NewMetricsHandler(metricsService)
	policyHandler := handlers.NewPolicyHandler(policyService)
	auditHandler := handlers.NewAuditHandler(auditRepo)

	secured.GET("/bastions", bastionHandler.List)
	secured.GET("/bastions/:id", bastionHandler.Get)
	secured.GET("/bastions/live", bastionHandler.Live)
	secured.GET("/sessions", sessionHandler.List)
	secured.GET("/sessions/live", sessionHandler.Live)
	secured.GET("/tunnels", tunnelHandler.List)
	secured.GET("/tunnels/live", tunnelHandler.Live)
	secured.GET("/metrics/summary", metricsHandler.Summary)
	secured.GET("/metrics/timeseries", metricsHandler.TimeSeries)
	secured.GET("/policies", policyHandler.List)
	secured.POST("/policies", middleware.RequireRoles("admin", "secops"), policyHandler.Create)
	secured.POST("/policies/evaluate", policyHandler.Evaluate)
	secured.GET("/audit/logs", middleware.RequireRoles("admin", "secops"), auditHandler.List)

	wsHandler := ws.NewHandler(hub, metrics)
	wsGroup := router.Group("/ws")
	if cfg.RequireAuth {
		wsGroup.Use(authMiddleware)
	}
	wsGroup.GET("/bastions", wsHandler.ServeTopic(ws.TopicBastions))
	wsGroup.GET("/sessions", wsHandler.ServeTopic(ws.TopicSessions))
	wsGroup.GET("/tunnels", wsHandler.ServeTopic(ws.TopicTunnels))
	wsGroup.GET("/metrics", wsHandler.ServeTopic(ws.TopicMetrics))

	srv := &http.Server{
		Addr:         cfg.Address(),
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	app := &App{
		Config:          cfg,
		Router:          router,
		Server:          srv,
		Simulator:       simulator,
		Hub:             hub,
		Redis:           redisClient,
		ShutdownTracing: shutdownTracing,
		CloseDB:         pool.Close,
	}
	return app, nil
}

func (a *App) Shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	if err := a.Server.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server shutdown: %w", err)
	}
	if a.Redis != nil {
		_ = a.Redis.Close()
	}
	if a.CloseDB != nil {
		a.CloseDB()
	}
	if a.ShutdownTracing != nil {
		if err := a.ShutdownTracing(ctx); err != nil {
			log.Printf("otel shutdown failed: %v", err)
		}
	}
	return nil
}
