package config

import (
	"os"
	"strings"
)

func FromEnv() Config {
	cfg := GetBaseConfig()
	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = port
	}
	if brokers := splitCSV(os.Getenv("KAFKA_BROKERS")); len(brokers) > 0 {
		cfg.Kafka.Brokers = brokers
	}
	if topic := os.Getenv("KAFKA_CONTACT_IMPORT_TOPIC"); topic != "" {
		cfg.Kafka.ContactImportTopic = topic
	}
	if group := os.Getenv("KAFKA_CONTACT_IMPORT_GROUP"); group != "" {
		cfg.Kafka.ConsumerGroup = group
	}
	return cfg
}

func splitCSV(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
