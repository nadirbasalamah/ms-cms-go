package kafkalib

import (
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type KafkaProducerConfig struct {
	BootstrapServer string
}

func (c *KafkaProducerConfig) InitProducer() (*kafka.Producer, error) {
	config := &kafka.ConfigMap{
		"bootstrap.servers": c.BootstrapServer,
	}

	return kafka.NewProducer(config)
}
