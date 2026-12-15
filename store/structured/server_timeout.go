package structured

import (
	"context"
	"time"
)

type serverTimeoutContextKey struct{}

// NewContextWithServerTimeout asks the store to have the server stop each write made with the context once the timeout,
// or the deadline of the context if sooner, has passed, so no write lands after its caller gave up on it.
func NewContextWithServerTimeout(ctx context.Context, timeout time.Duration) context.Context {
	return context.WithValue(ctx, serverTimeoutContextKey{}, timeout)
}

func ServerTimeoutFromContext(ctx context.Context) (time.Duration, bool) {
	if ctx == nil {
		return 0, false
	}
	timeout, ok := ctx.Value(serverTimeoutContextKey{}).(time.Duration)
	return timeout, ok && timeout > 0
}
