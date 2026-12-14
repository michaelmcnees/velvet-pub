package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addScopeToAPITokens(ctx context.Context) error {
	return schema.Alter(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.String("scope").Length(20).Default("mcp")
	})
}
