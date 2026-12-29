package domain

import (
	"github.com/google/uuid"
)

type Task struct {
	Id         uuid.UUID  `json:"id"`
	Code       string     `json:"code"`
	Translator Translator `json:"translator"`
	Status     Status     `json:"status"`
	Result     string     `json:"result"`
}

func (t *Task) Complete(output string) {
	t.Result = output
	t.Status = StatusCompleted
}

func (t *Task) Fail(err error) {
	t.Result = err.Error()
	t.Status = StatusFailed
}
