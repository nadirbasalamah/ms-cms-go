package routes

import (
	"auth-service/features"
	"auth-service/handlers"
	"common/middlewares"

	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func NewApp(repository *gorm.DB, jwtConfig middlewares.JWTConfig) *fiber.App {
	var (
		app         = fiber.New()
		authService = features.New(repository)
		authHandler = handlers.NewAuth(authService, jwtConfig)
	)

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	logMiddleware := middlewares.LoggerConfig{Config: zapMiddleware.Config{
		Logger: logger,
	}}

	app.Use(logMiddleware.Init())
	app.Use(helmet.New())

	authRoutes := app.Group("/auth")

	authRoutes.Post("/register", middlewares.ValidateBody(&features.RegisterRequest{}), authHandler.Register)
	authRoutes.Post("/login", middlewares.ValidateBody(&features.LoginRequest{}), authHandler.Login)

	return app
}
