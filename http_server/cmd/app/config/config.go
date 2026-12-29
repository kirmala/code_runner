package config

import "fmt"

type PostgresDB struct {
	Password string `env:"POSTGRES_PASSWORD" env-required:"true"`
	User     string `yaml:"user" env:"POSTGRES_USER"`
	DB       string `yaml:"db" env:"POSTGRES_DB"`

	Address Address `yaml:",inline" env-prefix:"POSTGRES_"`
}

func (p PostgresDB) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		p.Address.Host, p.Address.Port, p.User, p.Password, p.DB,
	)
}

type RedisDB struct {
	Password  string   `env:"REDIS_PASSWORD" env-required:"true"`
	Addresses []string `yaml:"addresses" env:"REDIS_ADDRESSES" env-separator:","`
}

type RabbitMQ struct {
	Address   Address `yaml:",inline" env-prefix:"RABBITMQ_"`
	QueueName string  `yaml:"queue_name" env:"RABBITMQ_QUEUE_NAME"`
}

type HTTPConfig struct {
	Address Address `yaml:",inline" env-prefix:"HTTP_"`
}

type PrometheusConfig struct {
	Address Address `yaml:",inline" env-prefix:"PROMETHEUS_"`
}

type AppConfig struct {
	RabbitMQ         `yaml:"rabbit_mq"`
	HTTPConfig       `yaml:"http"`
	PrometheusConfig `yaml:"prometheus"`
	PostgresDB       `yaml:"postgres_db"`
	RedisDB          `yaml:"redis_db"`
}
