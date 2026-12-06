package kafkalib

import (
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type KafkaConsumerConfig struct {
	BootstrapServer string
	GroupID         string
	AutoOffsetReset string
}

func (c *KafkaConsumerConfig) InitConsumer() (*kafka.Consumer, error) {
	config := &kafka.ConfigMap{
		"bootstrap.servers": c.BootstrapServer,
		"group.id":          c.GroupID,
		"auto.offset.reset": c.AutoOffsetReset,
	}

	return kafka.NewConsumer(config)
}
