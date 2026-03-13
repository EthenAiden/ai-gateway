package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config »´æ÷≈‰÷√Ω·ππ
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Etcd       EtcdConfig       `yaml:"etcd"`
	Redis      RedisConfig      `yaml:"redis"`
	MySQL      MySQLConfig      `yaml:"mysql"`
	Kafka      KafkaConfig      `yaml:"kafka"`
	Sentinel   SentinelConfig   `yaml:"sentinel"`
	Models     ModelsConfig     `yaml:"models"`
	Inpainting InpaintingConfig `yaml:"inpainting"`
}

// ServerConfig ∑˛ŒÒ∆˜≈‰÷√
type ServerConfig struct {
	Name         string        `yaml:"name"`
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

// EtcdConfig etcd≈‰÷√
type EtcdConfig struct {
	Endpoints   []string      `yaml:"endpoints"`
	DialTimeout time.Duration `yaml:"dial_timeout"`
	Username    string        `yaml:"username"`
	Password    string        `yaml:"password"`
}

// RedisConfig Redis≈‰÷√
type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
	PoolSize int    `yaml:"pool_size"`
}

// MySQLConfig MySQL≈‰÷√
type MySQLConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	Database     string `yaml:"database"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
	MaxOpenConns int    `yaml:"max_open_conns"`
}

// KafkaConfig Kafka≈‰÷√
type KafkaConfig struct {
	Brokers         []string `yaml:"brokers"`
	Topic           string   `yaml:"topic"`
	GroupID         string   `yaml:"group_id"`
	DeadLetterTopic string   `yaml:"dead_letter_topic"`
}

// SentinelConfig œﬁ¡˜»€∂œ≈‰÷√
type SentinelConfig struct {
	TokenQPSLimit    int           `yaml:"token_qps_limit"`
	ConcurrentLimit  int           `yaml:"concurrent_limit"`
	QueueTimeout     time.Duration `yaml:"queue_timeout"`
}

// ModelsConfig ƒ£–Õ≈‰÷√
type ModelsConfig struct {
	Text  []ModelEndpoint `yaml:"text"`
	Image []ModelEndpoint `yaml:"image"`
	Agent []ModelEndpoint `yaml:"agent"`
}

// ModelEndpoint ƒ£–Õ∂Àµ„≈‰÷√
type ModelEndpoint struct {
	Name     string `yaml:"name"`
	Weight   int    `yaml:"weight"`
	Endpoint string `yaml:"endpoint"`
}

// InpaintingConfig ÕºœÒ÷ÿªÊ≈‰÷√
type InpaintingConfig struct {
	SDEndpoint       string        `yaml:"sd_endpoint"`
	MaxRetry         int           `yaml:"max_retry"`
	RetryBackoff     time.Duration `yaml:"retry_backoff"`
	Timeout          time.Duration `yaml:"timeout"`
	SupportedFormats []string      `yaml:"supported_formats"`
}

var GlobalConfig *Config

// LoadConfig º”‘ÿ≈‰÷√Œƒº˛
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	GlobalConfig = &cfg
	return &cfg, nil
}

