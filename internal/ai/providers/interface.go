package providers

import (
	"context"
)

type Provider interface {
	GenerateOpenAPISpec(ctx context.Context, prompt string) (string, error)
	GenerateExamples(ctx context.Context, schema string) (string, error)
	EnhanceDescription(ctx context.Context, code string, currentDesc string) (string, error)
}
