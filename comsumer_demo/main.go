package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	rmq "github.com/apache/rocketmq-clients/golang/v5"
)

const (
	defaultEndpoint      = "115.191.42.222:62081"
	defaultTopic         = "heyuan_helios_personal"
	defaultConsumerGroup = "heyuan_helios_personal_demo_consumer"
)

func main() {
	endpoint := envOrDefault("ROCKETMQ_ENDPOINT", defaultEndpoint)
	topic := envOrDefault("ROCKETMQ_TOPIC", defaultTopic)
	consumerGroup := envOrDefault("ROCKETMQ_CONSUMER_GROUP", defaultConsumerGroup)

	consumer, err := rmq.NewSimpleConsumer(
		&rmq.Config{
			Endpoint:      endpoint,
			ConsumerGroup: consumerGroup,
		},
		rmq.WithSimpleAwaitDuration(5*time.Second),
		rmq.WithSimpleSubscriptionExpressions(map[string]*rmq.FilterExpression{
			topic: rmq.SUB_ALL,
		}),
	)
	if err != nil {
		log.Fatalf("create consumer: %v", err)
	}
	if err := consumer.Start(); err != nil {
		log.Fatalf("start consumer: %v", err)
	}
	defer func() {
		if err := consumer.GracefulStop(); err != nil {
			log.Printf("stop consumer: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Printf(
		"waiting endpoint=%s topic=%s consumer_group=%s; press Ctrl+C to stop\n",
		endpoint,
		topic,
		consumerGroup,
	)

	for {
		messages, err := consumer.Receive(ctx, 8, 30*time.Second)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, context.Canceled) {
				fmt.Println("consumer stopped")
				return
			}
			log.Printf("receive message: %v", err)
			time.Sleep(time.Second)
			continue
		}

		for _, message := range messages {
			fmt.Printf(
				"received topic=%s message_id=%s body=%q\n",
				message.GetTopic(),
				message.GetMessageId(),
				string(message.GetBody()),
			)

			ackCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := consumer.Ack(ackCtx, message)
			cancel()
			if err != nil {
				log.Printf("ack message_id=%s: %v", message.GetMessageId(), err)
				continue
			}
			fmt.Printf("acked message_id=%s\n", message.GetMessageId())
		}
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
