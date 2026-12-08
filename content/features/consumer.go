package features

import (
	"common/constant"
	"common/dtos"
	"context"
	"encoding/json/v2"
	"log"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func ConsumeFromKafka(consumer *kafka.Consumer, featureService Service) {
	err := consumer.Subscribe(constant.KAFKA_TOPIC_CMS, nil)

	if err != nil {
		log.Printf("failed to consume from kafka: %v\n", err)
	}

	for {
		message, err := consumer.ReadMessage(1 * time.Second)

		if err == nil {
			var record dtos.CreateContentRequest
			if err := json.Unmarshal(message.Value, &record); err != nil {
				log.Printf("failed to parse record: %v\n", err)
				break
			}
			content, err := featureService.Create(context.TODO(), &record)
			if err != nil {
				log.Printf("failed to create a new content: %v\n", err)
				break
			}
			log.Printf("new content with ID: %v is created\n", content.ID)
		}
	}
}
