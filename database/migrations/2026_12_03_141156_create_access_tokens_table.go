package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "access_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("token").Length(64).Unique()
		table.Timestamps()
	})
}
