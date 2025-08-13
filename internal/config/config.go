package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	HTTPAddr         string `yaml:"http_addr"`
	KafkaBroker      string `yaml:"kafka_broker"`
	KafkaTopic       string `yaml:"kafka_topic"`
	KafkaGroupID     string `yaml:"kafka_group_id"`
	CacheCapacity    int    `yaml:"cache_capacity"`
	DatabaseHost     string `yaml:"database_host"`
	DatabasePort     string `yaml:"database_port"`
	DatabaseUser     string `yaml:"database_user"`
	DatabasePassword string `yaml:"database_password"`
	DatabaseName     string `yaml:"database_name"`
	DatabaseSSLMode  string `yaml:"database_SSLMode"`
}

// загрузка конфигурации
func Load() (*Config, error) {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %v", err)
	}

	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}

	if cfg.KafkaBroker == "" {
		return nil, fmt.Errorf("kafka broker address is required")
	}

	if cfg.KafkaTopic == "" {
		cfg.KafkaTopic = "orders"
	}

	if cfg.KafkaGroupID == "" {
		cfg.KafkaGroupID = "order-service-group"
	}

	if cfg.CacheCapacity == 0 {
		cfg.CacheCapacity = 5
	}

	if cfg.DatabaseHost == "" {
		cfg.DatabaseHost = "localhost"
	}

	if cfg.DatabasePort == "" {
		cfg.DatabasePort = "5432"
	}

	if cfg.DatabaseUser == "" {
		cfg.DatabaseUser = "order_user"
	}

	if cfg.DatabasePassword == "" {
		cfg.DatabasePassword = "secure_password"
	}

	if cfg.DatabaseName == "" {
		cfg.DatabaseName = "order_service"
	}

	if cfg.DatabaseSSLMode == "" {
		cfg.DatabaseSSLMode = "disable"
	}

	return &cfg, nil
}
