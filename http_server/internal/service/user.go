package service

import (
	"context"

	"github.com/google/uuid"
)

type User interface {
	Login(ctx context.Context, login string, password string) (uuid.UUID, error)
	Register(login string, password string) error
}
