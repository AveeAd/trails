package server

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
	"gorm.io/gorm"
	_ "trails.aveead.com/auth/docs"
	"trails.aveead.com/auth/internal/config"
	"trails.aveead.com/auth/internal/handler"
	"trails.aveead.com/auth/internal/middleware"
	"trails.aveead.com/auth/internal/repository"
	"trails.aveead.com/auth/internal/service"
	"trails.aveead.com/auth/internal/utils"
)

type Server struct {
	app    *fiber.App
	config *config.Config
}

func New(cfg *config.Config, db *gorm.DB) *Server {
	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	oauthRepo := repository.NewOAuthRepository(db)

	// Initialize JWT manager
	jwtManager := utils.NewJWTManager(cfg.JWT)

	// Initialize services
	authService := service.NewAuthService(userRepo, jwtManager)
	oauthService := service.NewOAuthService(oauthRepo, userRepo, jwtManager, cfg.OAuth)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	oauthHandler := handler.NewOAuthHandler(oauthService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler(),
		AppName:      "Auth Service",
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(middleware.Logger())
	app.Use(cors.New(cors.Config{
		AllowOrigins: joinStrings(cfg.CORS.AllowedOrigins),
		AllowMethods: joinStrings(cfg.CORS.AllowedMethods),
		AllowHeaders: joinStrings(cfg.CORS.AllowedHeaders),
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
		})
	})

	// Swagger UI
	app.Get("/swagger/*", swagger.HandlerDefault)

	// API v1 routes
	v1 := app.Group("/api/v1")

	// Auth routes
	auth := v1.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)
	auth.Get("/profile", middleware.AuthMiddleware(jwtManager), authHandler.GetProfile)

	// OAuth2 routes
	oauth := v1.Group("/oauth")
	oauth.Get("/authorize", middleware.AuthMiddleware(jwtManager), oauthHandler.Authorize)
	oauth.Post("/token", oauthHandler.Token)
	oauth.Post("/introspect", oauthHandler.Introspect)
	oauth.Post("/revoke", oauthHandler.Revoke)

	return &Server{
		app:    app,
		config: cfg,
	}
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.config.Server.Port)
	log.Printf("Starting server on %s", addr)
	return s.app.Listen(addr)
}

func (s *Server) Shutdown() error {
	return s.app.Shutdown()
}

func joinStrings(strs []string) string {
	result := ""
	for i, str := range strs {
		if i > 0 {
			result += ","
		}
		result += str
	}
	return result
}
