package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLanguageTables(ctx context.Context) error {
	if err := createSchema(ctx, "language"); err != nil {
		return err
	}

	return runInOrder(ctx,
		createLanguagesTable,
		createScriptsTable,
		createPartsOfSpeechTable,
		createRelationTypesTable,
	)
}

func createLanguagesTable(ctx context.Context) error {
	err := schema.Create(ctx, "language.languages", func(table *schema.Blueprint) {
		table.Text("code")
		table.Text("name")
		table.Text("native_name")
		table.Text("direction").Default("ltr")
		table.Text("parent_code").Nullable()
		table.Boolean("is_active").Default(true)

		table.Primary("code")
		table.Foreign("parent_code").References("language.languages", "code")
		table.Check("languages_code_check", `code ~ '^[a-z]{2,3}(-[A-Za-z0-9]+)*$'`)
		table.Check("languages_direction_check", "direction IN ('ltr', 'rtl')")
	})
	if err != nil {
		return err
	}

	return db.Table("language.languages").Insert(ctx,
		db.Values{"code": "ar", "name": "Arabic", "native_name": "العربية", "direction": "rtl"},
		db.Values{"code": "ms", "name": "Malay", "native_name": "Bahasa Melayu", "direction": "ltr"},
		db.Values{"code": "en", "name": "English", "native_name": "English", "direction": "ltr"},
	)
}

func createScriptsTable(ctx context.Context) error {
	err := schema.Create(ctx, "language.scripts", func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name")
		table.Text("direction").Default("ltr")

		table.Check("scripts_code_check", `code ~ '^[A-Z][a-z]{3}$'`)
		table.Check("scripts_direction_check", "direction IN ('ltr', 'rtl')")
	})
	if err != nil {
		return err
	}

	return db.Table("language.scripts").Insert(ctx,
		db.Values{"code": "Arab", "name": "Arabic", "direction": "rtl"},
		db.Values{"code": "Latn", "name": "Latin", "direction": "ltr"},
	)
}

func createPartsOfSpeechTable(ctx context.Context) error {
	err := schema.Create(ctx, "language.parts_of_speech", func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name_en")
		table.Text("name_ms")
		table.Text("name_ar")
	})
	if err != nil {
		return err
	}

	return db.Table("language.parts_of_speech").Insert(ctx,
		db.Values{"code": "noun", "name_en": "Noun", "name_ms": "Kata nama", "name_ar": "اِسْم"},
		db.Values{"code": "verb", "name_en": "Verb", "name_ms": "Kata kerja", "name_ar": "فِعْل"},
		db.Values{"code": "particle", "name_en": "Particle", "name_ms": "Huruf", "name_ar": "حَرْف"},
		db.Values{"code": "adjective", "name_en": "Adjective", "name_ms": "Kata sifat", "name_ar": "صِفَة"},
		db.Values{"code": "phrase", "name_en": "Phrase", "name_ms": "Ungkapan", "name_ar": "عِبَارَة"},
	)
}

func createRelationTypesTable(ctx context.Context) error {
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
