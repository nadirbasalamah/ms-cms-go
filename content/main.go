package main

import (
	"common/constant"
	"common/db/drivers"
	"common/db/models"
	kafkalib "common/kafka"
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

	kafkaConfig := kafkalib.KafkaConsumerConfig{
		BootstrapServer: utils.GetConfig(constant.KAFKA_BOOTSTRAP_SERVER),
		GroupID:         utils.GetConfig(constant.KAFKA_GROUP_ID),
		AutoOffsetReset: utils.GetConfig(constant.KAFKA_AUTO_OFFSET_RESET),
	}

	consumer, err := kafkaConfig.InitConsumer()

	if err != nil {
		log.Fatalf("failed to initialize kafka consumer: %v", err)
	}

	featureService := features.New(repository)

	app := routes.NewApp(featureService)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	appPort := fmt.Sprintf(":%s", utils.GetConfig(constant.CONTENT_SERVICE_PORT))
	go func() {
		log.Printf("Content service starting on port %s...\n", appPort)
		if err := app.Listen(appPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("failed to start content service: %v", err)
		}
	}()

	go func() {
		features.ConsumeFromKafka(consumer, featureService)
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
	if err := consumer.Close(); err != nil {
		log.Fatalf("error occurred when kafka consumer closed: %v", err)
	}
}
