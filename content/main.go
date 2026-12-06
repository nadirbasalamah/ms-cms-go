package main

import (
	"common/constant"
	"common/db/drivers"
	"common/db/models"
	"common/utils"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"content-service/features"
	"content-service/routes"
)

func main() {
	dbConfig := drivers.DBConfig{
		Username: utils.GetConfig(constant.DB_USERNAME),
		Password: utils.GetConfig(constant.DB_PASSWORD),
		Database: utils.GetConfig(constant.DB_NAME),
		Host:     utils.GetConfig(constant.DB_HOST),
		Port:     utils.GetConfig(constant.DB_PORT),
	}
	repository := dbConfig.InitDB()
	if err := repository.AutoMigrate(&models.Content{}); err != nil {
		log.Fatalf("content database migration failed: %v", err)
	}

	app := routes.NewApp(features.New(repository))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	appPort := fmt.Sprintf(":%s", utils.GetConfig(constant.CONTENT_SERVICE_PORT))
	go func() {
		log.Printf("Content service starting on port %s...\n", appPort)
		if err := app.Listen(appPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("failed to start content service: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Fatalf("content service forced to shut down: %v", err)
	}
	if err := drivers.CloseDB(repository); err != nil {
		log.Fatalf("error occurred when database closed: %v", err)
	}
}
