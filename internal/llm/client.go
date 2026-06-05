package llm

import "context"

type Client interface {
	Complete(ctx context.Context, prefix, suffix string) (string, error)
}
