package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/divyasree67/contact-import-api/api/config"
	kafkamessaging "github.com/divyasree67/contact-import-api/messaging/kafka"
	"github.com/divyasree67/contact-import-api/resources"
)

func main() {
	cfg := config.FromEnv()
	if len(cfg.Kafka.Brokers) == 0 {
		log.Fatal("KAFKA_BROKERS is required for contact import worker")
	}

	consumer, err := kafkamessaging.NewContactImportConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.ContactImportTopic,
		cfg.Kafka.ConsumerGroup,
		resources.GetContactDataStorage(),
		resources.GetContactImportJobDataStorage(),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer consumer.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("contact import worker listening on kafka topic %s", cfg.Kafka.ContactImportTopic)
	if err := consumer.Run(ctx); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
