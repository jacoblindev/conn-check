package checker

import (
	"context"
	"sftp-check/pkg/models"
)

type Checker interface {
	Check(ctx context.Context, input models.Input) (*models.Output, error)
}
