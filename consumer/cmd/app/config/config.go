package config

import "fmt"

type RabbitMQ struct {
	Host      string `yaml:"host" env:"RABBITMQ_HOST"`
	Port      string `yaml:"port" env:"RABBITMQ_PORT"`
	QueueName string `yaml:"queue_name" env:"RABBITMQ_QUEUE_NAME"`
}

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

type ContainerResource struct {
	Memory    int64  `yaml:"memory"`
	NanoCPUs  int64  `yaml:"nano_cpus"`
	PidsLimit *int64 `yaml:"pids_limit"`
}

type Runner struct {
	ImageName         string            `yaml:"image_name"`
	ClientVersion     string            `yaml:"client_version"`
	ContainerResource ContainerResource `yaml:"container_resource"`
}

type AppConfig struct {
	RabbitMQ   `yaml:"rabbit_mq"`
	PostgresDB `yaml:"postgres_db"`
	Runner     `yaml:"runner"`
}
