package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLinksTable(ctx context.Context) error {
	return schema.Create(ctx, "links", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.Text("url")
		table.BigInteger("clicks").Default(0)
		table.Timestamps()
	})
}
