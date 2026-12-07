package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"tradex/internal/cache"
	"tradex/internal/config"
	"tradex/internal/database"
	"tradex/internal/middleware"
	"tradex/internal/modules/auth"
	"tradex/internal/modules/market"
	"tradex/internal/modules/order"
	"tradex/internal/modules/portfolio"
	"tradex/internal/modules/watchlist"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "tradex/docs"
)

// @title TradeX API
// @version 1.0
// @description REST API documentation for the TradeX paper trading platform.
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// 1. Load application configuration.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// 2. Connect to PostgreSQL.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer db.Close()

	redisClient, err := cache.Connect(ctx, cfg.RedisAddr)
	if err != nil {
		return fmt.Errorf("initialize redis: %w", err)
	}
	defer redisClient.Close()
	gin.SetMode(gin.ReleaseMode)
	// 3. Initialize Gin.
	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		return fmt.Errorf("configure trusted proxies: %w", err)
	}

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			return origin == "https://trading-frontend-two-green.vercel.app" ||
				origin == "http://localhost:3000" ||
				(strings.HasPrefix(origin, "https://trading-frontend-") &&
					strings.HasSuffix(origin, "-ritik-gargs-projects.vercel.app"))
		},
		AllowMethods:  []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders: []string{"Content-Length"},
		MaxAge:        12 * time.Hour,
	}))

	// router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// 4. Application health endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "tradex-api",
		})
	})

	// 5. Database health endpoint.
	router.GET("/health/db", func(c *gin.Context) {
		pingCtx, cancel := context.WithTimeout(
			c.Request.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := db.Ping(pingCtx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "disconnected",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"database": "connected",
		})
	})

	// Initialize authentication dependencies.
	authRepository := auth.NewRepository(db)
	sessionRepository := auth.NewSessionRepository(db)

	authService := auth.NewService(
		authRepository,
		sessionRepository,
		cfg.JWTSecret,
	)

	authHandler := auth.NewHandler(authService)

	//Initialize market dependenices
	// Initialize market dependencies.
	marketRepository := market.NewRepository(db)
	quoteRepository := market.NewQuoteRepository(db)

	// Initialize Redis quote cache.
	quoteCache := cache.NewQuoteCache(redisClient)
	nseClient := market.NewNSEClient()

	marketService := market.NewService(
		marketRepository,
		quoteRepository,
		quoteCache,
		nseClient,
	)

	marketHandler := market.NewHandler(marketService)
	// Initialize watchlist dependencies.
	watchlistRepository := watchlist.NewWatchlistRepository(db)
	watchlistService := watchlist.NewWatchlistService(watchlistRepository)
	watchlistHandler := watchlist.NewHandler(watchlistService)

	orderRepo := order.NewOrderRepository(db)
	paperRepo := order.NewPaperRepository(db)

	orderService := order.NewOrderService(
		orderRepo,
		paperRepo,
		marketService,
	)

	orderHandler := order.NewOrderHandler(orderService)

	// Initialize portfolio dependencies.
	portfolioRepository := portfolio.NewRepository(db)

	portfolioService := portfolio.NewService(
		portfolioRepository,
		marketService,
	)

	portfolioHandler := portfolio.NewHandler(portfolioService)

	// Register authentication routes.
	api := router.Group("/api/v1")

	// Public routes.
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/refresh", authHandler.Refresh)
	api.POST("/auth/logout", authHandler.Logout)

	api.GET("/stocks", marketHandler.GetAll)
	api.GET("/stocks/:exchange/:symbol", marketHandler.GetBySymbol)
	api.GET("/stocks/:exchange/:symbol/quote", marketHandler.GetQuote)
	api.POST(
		"/stocks/:exchange/:symbol/refresh",
		marketHandler.RefreshQuote,
	)
	// Protected routes.
	// Protected routes.
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))

	protected.GET("/users/me", authHandler.Me)

	// Watchlist routes.
	protected.POST("/watchlists", watchlistHandler.Create)
	protected.POST("/orders", orderHandler.PlaceOrder)
	protected.POST("/orders/:id/execute", orderHandler.ExecuteOrder)
	protected.GET("/orders", orderHandler.GetOrderHistory)
	protected.POST("/orders/:id/cancel", orderHandler.CancelOrder)
	protected.GET("/watchlists", watchlistHandler.GetAll)
	protected.POST("/watchlists/:id/stocks", watchlistHandler.AddStock)
	protected.DELETE("/watchlists/:id/stocks/:instrument_id", watchlistHandler.RemoveStock)
	protected.GET("/watchlists/:id/stocks", watchlistHandler.GetStocks)

	protected.GET("/paper-trading/account", orderHandler.GetPaperAccount)
	protected.GET("/paper-trading/portfolio", orderHandler.GetPortfolio)
	protected.GET("/portfolio", portfolioHandler.GetSummary)
	// 6. Start HTTP server.
	address := ":" + cfg.Port

	log.Printf("TradeX API starting on port %s", cfg.Port)

	if err := router.Run(address); err != nil {
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}
