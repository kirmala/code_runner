package docker

import (
	"context"
	"fmt"
	"io"
	"time"

	"regexp"
	"strings"
	"unicode"

	"github.com/kirmala/code_runner/consumer/cmd/app/config"
	"github.com/kirmala/code_runner/consumer/internal/domain"
	"github.com/kirmala/code_runner/consumer/internal/service/language"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

const executionTimeout = 10 * time.Second

type Runner struct {
	cli       *client.Client
	imageName string
	resource  config.ContainerResource
}

func cleanContainerOutput(output string) string {
	ansiEsc := regexp.MustCompile(`\x1B[@-_][0-?]*[ -/]*[@-~]`)
	output = ansiEsc.ReplaceAllString(output, "")

	// 2. Remove non-printable characters (keep newlines and tabs)
	var cleaned strings.Builder
	for _, r := range output {
		if unicode.IsPrint(r) || r == '\n' || r == '\t' || r == '\r' {
			cleaned.WriteRune(r)
		}
	}
	output = cleaned.String()

	// 3. Ensure valid UTF-8
	output = strings.ToValidUTF8(output, "")

	// 4. Trim and ensure non-empty
	output = strings.TrimSpace(output)
	if output == "" {
		output = "[empty output after cleaning]"
	}
	return output
}

func NewRunner(imageName string, clientVersion string, resource config.ContainerResource) (*Runner, error) {
	cli, err := client.New(client.WithAPIVersion(clientVersion))
	if err != nil {
		return nil, fmt.Errorf("creating client: %w", err)
	}

	_, err = cli.ImageInspect(context.Background(), imageName)
	if err != nil {
		return nil, fmt.Errorf("inspecting image: %w", err)
	}

	return &Runner{cli: cli, resource: resource, imageName: imageName}, nil
}

func (r *Runner) Run(ctx context.Context, task domain.Task) (domain.Task, error) {
	lang, ok := language.Find(task.Translator)
	if !ok {
		return domain.Task{}, fmt.Errorf("unsupported translator: %v", task.Translator)
	}
	cmd := lang.Command(task.Code)

	resp, err := r.cli.ContainerCreate(ctx, r.containerOptions(cmd))
	if err != nil {
		return domain.Task{}, fmt.Errorf("creating container: %w", err)
	}

	defer func() {
		_, _ = r.cli.ContainerRemove(ctx, resp.ID, client.ContainerRemoveOptions{})
	}()

	ctx, cancel := context.WithTimeout(ctx, executionTimeout)
	defer cancel()

	if err := r.execute(ctx, resp.ID); err != nil {
		return domain.Task{}, err
	}

	output, err := r.readOutput(ctx, resp.ID)
	if err != nil {
		return domain.Task{}, err
	}

	task.Complete(output)

	return task, nil
}

func (r *Runner) containerOptions(cmd []string) client.ContainerCreateOptions {
	return client.ContainerCreateOptions{
		Config: &container.Config{
			Image: r.imageName,
			Cmd:   cmd,
		},
		HostConfig: &container.HostConfig{
			Resources: container.Resources{
				Memory:    r.resource.Memory,
				NanoCPUs:  r.resource.NanoCPUs,
				PidsLimit: r.resource.PidsLimit,
			},
			NetworkMode:    "none",
			ReadonlyRootfs: false,
		},
	}
}

func (r *Runner) execute(ctx context.Context, containerID string) error {
	if _, err := r.cli.ContainerStart(ctx, containerID, client.ContainerStartOptions{}); err != nil {
		return fmt.Errorf("starting container: %w", err)
	}

	res := r.cli.ContainerWait(ctx, containerID, client.ContainerWaitOptions{Condition: container.WaitConditionNotRunning})
	select {
	case err := <-res.Error:
		if err != nil {
			return fmt.Errorf("running container: %w", err)
		}
	case <-res.Result:
	}
	return nil
}

func (r *Runner) readOutput(ctx context.Context, containerID string) (string, error) {
	out, err := r.cli.ContainerLogs(ctx, containerID, client.ContainerLogsOptions{ShowStdout: true, ShowStderr: true})
	if err != nil {
		return "", fmt.Errorf("collecting container logs: %w", err)
	}
	defer func() { _ = out.Close() }()

	output, err := io.ReadAll(out)
	if err != nil {
		return "", fmt.Errorf("reading container logs: %w", err)
	}
	return cleanContainerOutput(string(output)), nil
}
