package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLanguageRelationTypesTable(ctx context.Context) error {
	if err := createSchema(ctx, "language"); err != nil {
		return err
	}

	err := schema.Create(ctx, "language.relation_types", func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name")
		table.Boolean("is_symmetric")
	})
	if err != nil {
		return err
	}

	return db.Table("language.relation_types").Insert(ctx,
		db.Values{"code": "synonym", "name": "Synonym", "is_symmetric": true},
		db.Values{"code": "antonym", "name": "Antonym", "is_symmetric": true},
		db.Values{"code": "related", "name": "Related", "is_symmetric": true},
		db.Values{"code": "derived_from", "name": "Derived from", "is_symmetric": false},
		db.Values{"code": "broader", "name": "Broader than", "is_symmetric": false},
		db.Values{"code": "collocation", "name": "Used with", "is_symmetric": false},
		db.Values{"code": "feminine_of", "name": "Feminine of", "is_symmetric": false},
		db.Values{"code": "plural_of", "name": "Plural of", "is_symmetric": false},
	)
}
