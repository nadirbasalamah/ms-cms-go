package main

import (
	"common/constant"
	"common/middlewares"
	"common/utils"
	"fmt"
	"gateway/handlers"
	"log"
	"strconv"

	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"go.uber.org/zap"
)

func main() {
	app := fiber.New()

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	logMiddleware := middlewares.LoggerConfig{
		Config: zapMiddleware.Config{
			Logger: logger,
		},
	}

	expireDuration, _ := strconv.Atoi(utils.GetConfig(constant.JWT_EXPIRE_DURATION))

	jwtConfig := middlewares.JWTConfig{
		SecretKey:       utils.GetConfig(constant.JWT_SECRET_KEY),
		ExpiresDuration: expireDuration,
	}

	jwtMiddleware := jwtConfig.Init()

	app.Use(logMiddleware.Init())
	app.Use(helmet.New())

	authRoutes := app.Group("/api/v1/auth")

	authRoutes.Post("/register", handlers.Register)

	authRoutes.Post("/login", handlers.Login)

	contentRoutes := app.Group("/api/v1", jwtMiddleware, middlewares.VerifyToken())

	contentRoutes.Get("/contents", handlers.GetContents)
	contentRoutes.Get("/contents/:id", handlers.GetContent)
	contentRoutes.Post("/contents", handlers.CreateContent)
	contentRoutes.Post("/contents/import", handlers.ImportContents)
	contentRoutes.Patch("/contents/:id", handlers.UpdateContent)
	contentRoutes.Delete("/contents/:id", handlers.DeleteContent)

	appPort := fmt.Sprintf(":%s", utils.GetConfig("PORT"))

	log.Fatal(app.Listen(appPort))
}
