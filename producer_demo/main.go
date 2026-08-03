package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	rmq "github.com/apache/rocketmq-clients/golang/v5"
)

const (
	defaultEndpoint = "115.191.42.222:62081"
	defaultTopic    = "heyuan_helios_personal"
)

func main() {
	endpoint := envOrDefault("ROCKETMQ_ENDPOINT", defaultEndpoint)
	topic := envOrDefault("ROCKETMQ_TOPIC", defaultTopic)
	body := envOrDefault(
		"ROCKETMQ_MESSAGE",
		fmt.Sprintf("hello from producer_demo at %s", time.Now().Format(time.RFC3339)),
	)

	producer, err := rmq.NewProducer(
		&rmq.Config{Endpoint: endpoint},
		rmq.WithTopics(topic),
	)
	if err != nil {
		log.Fatalf("create producer: %v", err)
	}
	if err := producer.Start(); err != nil {
		log.Fatalf("start producer: %v", err)
	}
	defer func() {
		if err := producer.GracefulStop(); err != nil {
			log.Printf("stop producer: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	receipts, err := producer.Send(ctx, &rmq.Message{
		Topic: topic,
		Body:  []byte(body),
	})
	if err != nil {
		log.Fatalf("send message: %v", err)
	}

	for _, receipt := range receipts {
		fmt.Printf(
			"sent topic=%s message_id=%s offset=%d body=%q\n",
			topic,
			receipt.MessageID,
			receipt.Offset,
			body,
		)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
