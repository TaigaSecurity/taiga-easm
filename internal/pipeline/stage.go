package pipeline

import "context"

type Stage interface {
	Name() string
	Run(ctx context.Context, in []Asset) ([]Asset, error)
}
