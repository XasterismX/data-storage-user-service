package consumer

import (
	"context"
	"log"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

const (
	timeoutDuration = 5000
)

type Consumer struct {
	consumer *kafka.Consumer
	handler  Handler
	stop     bool
}
type Handler interface {
	HandlerMessage(ctx context.Context, message []byte, offset kafka.Offset) error
}

func NewConsumer(handler Handler, address []string, consumerGroup, topic string) (*Consumer, error) {
	cfgMap := kafka.ConfigMap{
		"bootstrap.servers":        strings.Join(address, ","),
		"group.id":                 consumerGroup,
		"session.timeout.ms":       10000,
		"enable.auto.commit":       true,
		"enable.auto.offset.store": false,
		"auto.commit.interval.ms":  5000,
	}
	reader, err := kafka.NewConsumer(&cfgMap)
	if err != nil {
		return nil, err
	}
	if err = reader.SubscribeTopics([]string{topic}, nil); err != nil {
		return nil, err
	}

	return &Consumer{
		consumer: reader,
		handler:  handler,
	}, nil
}

func (c *Consumer) Start() {
	for {
		if c.stop {
			break
		}
		kafkaMsg, err := c.consumer.ReadMessage(timeoutDuration)
		if err != nil {
			log.Printf("Error reading message: %s\n", err)
		}
		if kafkaMsg == nil {
			continue
		}
		if err := c.handler.HandlerMessage(context.Background(), kafkaMsg.Value, kafkaMsg.TopicPartition.Offset); err != nil {
			log.Printf("Error handling message: %s\n", err)
			continue
		}
		if _, err := c.consumer.StoreMessage(kafkaMsg); err != nil {
			log.Fatalf("Error storing message: %s\n", err)
			continue
		}

	}
}
func (c *Consumer) Stop() error {
	c.stop = true
	if _, err := c.consumer.Commit(); err != nil {
		return err
	}
	return c.consumer.Close()

}
