package config

type Kafka struct {
	Brokers            []string
	ContactImportTopic string
	ConsumerGroup      string
}
