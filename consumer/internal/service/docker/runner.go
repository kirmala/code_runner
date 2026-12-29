package docker

import (
	"context"
	"fmt"

	"github.com/kirmala/code_runner/consumer/cmd/app/config"
	"github.com/kirmala/code_runner/consumer/internal/domain"
	"github.com/kirmala/code_runner/consumer/internal/service/language"
)

type Runner struct {
	sandbox *sandbox
}

func NewRunner(imageName string, clientVersion string, resource config.ContainerResource) (*Runner, error) {
	sandbox, err := newSandbox(imageName, clientVersion, resource)
	if err != nil {
		return nil, err
	}
	return &Runner{sandbox: sandbox}, nil
}

func (r *Runner) Run(ctx context.Context, task domain.Task) (domain.Task, error) {
	lang, ok := language.Find(task.Translator)
	if !ok {
		return domain.Task{}, fmt.Errorf("unsupported translator: %v", task.Translator)
	}

	out, err := r.sandbox.run(ctx, lang.Command(task.Code))
	if err != nil {
		return domain.Task{}, err
	}

	task.Complete(out.clean())
	return task, nil
}
