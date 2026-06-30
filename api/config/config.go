package config

import "time"

type Config struct {
	Port       string
	SessionTTL time.Duration
	User       User
	Kafka      Kafka
}

func Default() Config {
	return Config{
		Port:       "8080",
		SessionTTL: 24 * time.Hour,
		Kafka: Kafka{
			ContactImportTopic: "contact-imports",
		},
		User: User{
			UserStorage:             Storage{Name: "users"},
			SessionStorage:          Storage{Name: "user_sessions"},
			ContactStorage:          Storage{Name: "contacts"},
			ContactImportJobStorage: Storage{Name: "contact_import_jobs"},
		},
	}
}
