package docker

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/kirmala/code_runner/consumer/cmd/app/config"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

const executionTimeout = 10 * time.Second

type sandbox struct {
	cli       *client.Client
	imageName string
	resource  config.ContainerResource
}

func newSandbox(imageName string, clientVersion string, resource config.ContainerResource) (*sandbox, error) {
	cli, err := client.New(client.WithAPIVersion(clientVersion))
	if err != nil {
		return nil, fmt.Errorf("creating client: %w", err)
	}

	_, err = cli.ImageInspect(context.Background(), imageName)
	if err != nil {
		return nil, fmt.Errorf("inspecting image: %w", err)
	}

	return &sandbox{cli: cli, imageName: imageName, resource: resource}, nil
}

func (s *sandbox) run(ctx context.Context, cmd []string) (output, error) {
	resp, err := s.cli.ContainerCreate(ctx, s.containerOptions(cmd))
	if err != nil {
		return "", fmt.Errorf("creating container: %w", err)
	}

	defer func() {
		_, _ = s.cli.ContainerRemove(ctx, resp.ID, client.ContainerRemoveOptions{})
	}()

	ctx, cancel := context.WithTimeout(ctx, executionTimeout)
	defer cancel()

	if err := s.execute(ctx, resp.ID); err != nil {
		return "", err
	}

	return s.readOutput(ctx, resp.ID)
}

func (s *sandbox) containerOptions(cmd []string) client.ContainerCreateOptions {
	return client.ContainerCreateOptions{
		Config: &container.Config{
			Image: s.imageName,
			Cmd:   cmd,
		},
		HostConfig: &container.HostConfig{
			Resources: container.Resources{
				Memory:    s.resource.Memory,
				NanoCPUs:  s.resource.NanoCPUs,
				PidsLimit: s.resource.PidsLimit,
			},
			NetworkMode:    "none",
			ReadonlyRootfs: false,
		},
	}
}

func (s *sandbox) execute(ctx context.Context, containerID string) error {
	if _, err := s.cli.ContainerStart(ctx, containerID, client.ContainerStartOptions{}); err != nil {
		return fmt.Errorf("starting container: %w", err)
	}

	res := s.cli.ContainerWait(ctx, containerID, client.ContainerWaitOptions{Condition: container.WaitConditionNotRunning})
	select {
	case err := <-res.Error:
		if err != nil {
			return fmt.Errorf("running container: %w", err)
		}
	case <-res.Result:
	}
	return nil
}

func (s *sandbox) readOutput(ctx context.Context, containerID string) (output, error) {
	out, err := s.cli.ContainerLogs(ctx, containerID, client.ContainerLogsOptions{ShowStdout: true, ShowStderr: true})
	if err != nil {
		return "", fmt.Errorf("collecting container logs: %w", err)
	}
	defer func() { _ = out.Close() }()

	raw, err := io.ReadAll(out)
	if err != nil {
		return "", fmt.Errorf("reading container logs: %w", err)
	}
	return output(raw), nil
}
