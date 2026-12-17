package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database               DatabaseConfig         `yaml:"database"`
	Redis                  RedisConfig            `yaml:"redis"`
	Kafka                  KafkaConfig            `yaml:"kafka"`
	Gateway                GatewayConfig          `yaml:"gateway"`
	MeterServiceSettings   MeterServiceSettings   `yaml:"MeterServiceSettings"`
	BillingServiceSettings BillingServiceSettings `yaml:"BillingServiceSettings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type KafkaConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	ReadingTopic string `yaml:"reading_topic"`
	BillingGroup string `yaml:"billing_group"`
}

type GatewayConfig struct {
	HTTPAddr        string `yaml:"http_addr"`
	MeterGRPCAddr   string `yaml:"meter_grpc_addr"`
	BillingGRPCAddr string `yaml:"billing_grpc_addr"`
	SwaggerPath     string `yaml:"swagger_path"`
}

type MeterServiceSettings struct {
	GRPCAddr        string `yaml:"grpc_addr"`
	BillingGRPCAddr string `yaml:"billing_grpc_addr"`
}

type BillingServiceSettings struct {
	GRPCAddr string `yaml:"grpc_addr"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать файл конфигурации: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("не удалось разобрать YAML-конфигурацию: %w", err)
	}
	return &cfg, nil
}
