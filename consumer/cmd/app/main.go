package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kirmala/code_runner/consumer/cmd/app/config"
	"github.com/kirmala/code_runner/consumer/internal/api/rabbitmq"
	"github.com/kirmala/code_runner/consumer/internal/repository/postgres"
	"github.com/kirmala/code_runner/consumer/internal/service"
	"github.com/kirmala/code_runner/consumer/internal/service/basic"
	"github.com/kirmala/code_runner/consumer/internal/service/docker"
	"github.com/kirmala/code_runner/consumer/internal/service/k8s"
	slogctx "github.com/veqryn/slog-context"
)

// http://localhost:15672/api/healthchecks/node

func main() {
	h := slogctx.NewHandler(slog.NewJSONHandler(os.Stdout, nil), nil)
	slog.SetDefault(slog.New(h).With(slog.String("service", "consumer")))

	appFlags := config.ParseFlags()
	var cfg config.AppConfig
	err := config.Load(appFlags.ConfigPath, &cfg)
	if err != nil {
		slog.Error("config load failed", slog.Any("error", err))
		return
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.PostgresDB.Host, cfg.PostgresDB.Port, cfg.PostgresDB.User, cfg.PostgresDB.Password, cfg.PostgresDB.DB)

	db, err := postgres.Connect(connStr)
	if err != nil {
		slog.Error("connect postgres failed", slog.Any("error", err))
		return
	}

	taskRepo := postgres.NewTaskStorage(db)

	var runner service.Runner

	runnerType, err := config.ParseRunnerType(os.Getenv("RUNNER_TYPE"))
	if err != nil {
		slog.Error("parse runner type failed", slog.Any("error", err))
		return
	}
	slog.Info("runner type", slog.String("type", runnerType.String()))

	switch runnerType {
	case config.KubernetesRunner:
		namespace := os.Getenv("K8S_NAMESPACE")
		if namespace == "" {
			namespace = "dev"
		}
		runner, err = k8s.NewRunner(namespace)
		if err != nil {
			slog.Error("create k8s runner failed", slog.Any("error", err))
			return
		}
	case config.DockerRunner:
		runner, err = docker.NewRunner(cfg.ImageName, cfg.ClientVersion, cfg.ContainerResource)
		if err != nil {
			slog.Error("create docker client failed", slog.Any("error", err))
			return
		}
	}

	taskService := basic.NewTask(taskRepo, runner)

	rabbitMQAddr := fmt.Sprintf("amqp://guest:guest@%s:%s", cfg.RabbitMQ.Host, cfg.RabbitMQ.Port)

	middlewares := []rabbitmq.Middleware{rabbitmq.LoggerMiddleware, rabbitmq.CorrelationIdMiddleware}

	TaskReceiver, err := rabbitmq.NewTaskReceiver(rabbitMQAddr, cfg.QueueName, runner, taskService, middlewares)
	if err != nil {
		slog.Error("create rabbitMQ failed", slog.Any("error", err))
		return
	}
	defer func() {
		slog.Info("closing ampq connection")
		err := TaskReceiver.Close()
		if err != nil {
			slog.Error("close ampq connection failed", slog.Any("error", err))
		}
	}()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	slog.Info("start receiving")
	err = TaskReceiver.Receive(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("task receiver closed with error", slog.Any("error", err))
	} else {
		slog.Info("task receiver stopped gracefully")
	}
}
