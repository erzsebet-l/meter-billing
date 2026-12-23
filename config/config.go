package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	Kafka    KafkaConfig    `yaml:"kafka"`
	Redis    RedisConfig    `yaml:"redis"`

	MeterServiceSettings   MeterServiceSettings   `yaml:"MeterServiceSettings"`
	BillingServiceSettings BillingServiceSettings `yaml:"BillingServiceSettings"`
	APIGatewaySettings     APIGatewaySettings     `yaml:"APIGatewaySettings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
}

type KafkaConfig struct {
	Host               string `yaml:"host"`
	Port               int    `yaml:"port"`
	MeterReadingsTopic string `yaml:"meter_readings_topic"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type MeterServiceSettings struct {
	GRPCPort           int    `yaml:"grpc_port"`
	BillingGRPCAddress string `yaml:"billing_grpc_address"`
}

type BillingServiceSettings struct {
	GRPCPort int `yaml:"grpc_port"`
}

type APIGatewaySettings struct {
	HTTPPort           int    `yaml:"http_port"`
	MeterGRPCAddress   string `yaml:"meter_grpc_address"`
	BillingGRPCAddress string `yaml:"billing_grpc_address"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать файл конфигурации: %w", err)
	}
	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("не удалось разобрать YAML: %w", err)
	}
	return &config, nil
}
