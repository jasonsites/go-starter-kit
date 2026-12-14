// Package requestctx carries request metadata independently of HTTP and logging.
package requestctx

import "context"

type Identity struct {
	TenantID,
	TraceID,
	UserID string
}

type key struct{}

func With(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, key{}, id)
}

func From(ctx context.Context) Identity {
	id, _ := ctx.Value(key{}).(Identity)
	return id
}
