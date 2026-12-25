package config

import "fmt"

type PostgresDB struct {
	Password string `env:"POSTGRES_PASSWORD" env-required:"true"`
	User     string `yaml:"user" env:"POSTGRES_USER"`
	DB       string `yaml:"db" env:"POSTGRES_DB"`

	Host string `yaml:"host" env:"POSTGRES_HOST"`
	Port string `yaml:"port" env:"POSTGRES_PORT"`
}

func (p PostgresDB) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		p.Host, p.Port, p.User, p.Password, p.DB,
	)
}

type RedisDB struct {
	Password  string   `env:"REDIS_PASSWORD" env-required:"true"`
	Addresses []string `yaml:"addresses" env:"REDIS_ADDRESSES" env-separator:","`
}

type RabbitMQ struct {
	Host      string `yaml:"host" env:"RABBITMQ_HOST"`
	Port      string `yaml:"port" env:"RABBITMQ_PORT"`
	QueueName string `yaml:"queue_name" env:"RABBITMQ_QUEUE_NAME"`
}

type HTTPConfig struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

type PrometheusConfig struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

type AppConfig struct {
	RabbitMQ         `yaml:"rabbit_mq"`
	HTTPConfig       `yaml:"http"`
	PrometheusConfig `yaml:"prometheus"`
	PostgresDB       `yaml:"postgres_db"`
	RedisDB          `yaml:"redis_db"`
}
