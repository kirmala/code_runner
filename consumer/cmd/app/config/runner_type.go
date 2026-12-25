package config

import "fmt"

type RunnerType int

const (
	UnknownRunner RunnerType = iota
	DockerRunner
	KubernetesRunner
)

func ParseRunnerType(runnerType string) (RunnerType, error) {
	switch runnerType {
	case "", "docker":
		return DockerRunner, nil
	case "kubernetes":
		return KubernetesRunner, nil
	default:
		return UnknownRunner, fmt.Errorf("unknown runner type: %q", runnerType)
	}
}

func (t RunnerType) String() string {
	switch t {
	case DockerRunner:
		return "docker"
	case KubernetesRunner:
		return "kubernetes"
	default:
		return "unknown"
	}
}
