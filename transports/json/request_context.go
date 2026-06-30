package transports

import "context"

func NilSafeContext(c BaseContext) context.Context {
	if c == nil || c.Context() == nil {
		return context.Background()
	}
	return c.Context()
}
