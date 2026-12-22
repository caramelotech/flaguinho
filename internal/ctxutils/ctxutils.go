package ctxutils

import (
	"context"
)

// EMAIL_KEY guarda no contexto o email de quem fez a requisição.
const EMAIL_KEY = "current_user_email"

func SetContext(ctx context.Context, key string, value any) context.Context {
	ctx = context.WithValue(ctx, key, value)
	return ctx
}

func GetValueCtx(ctx context.Context, key string) any {
	value := ctx.Value(key)
	return value
}
