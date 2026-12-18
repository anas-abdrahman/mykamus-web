package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

// The codes of the languages the dictionary starts with. Arabic is what the entries are written in; the others are the
// languages the meanings are written in.
const (
	languageArabic  = "ar"
	languageMalay   = "ms"
	languageEnglish = "en"
)

func createLanguageTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaLanguage); err != nil {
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
	err := schema.Create(ctx, tables.Languages, func(table *schema.Blueprint) {
		table.Text("code")
		table.Text("name")
		table.Text("direction").Default(string(models.LeftToRight))
		table.Text("parent_code").Nullable()

		table.Primary("code")
		table.Foreign("parent_code").References(tables.Languages, "code")
		table.Check("languages_code_check", `code ~ '^[a-z]{2,3}(-[A-Za-z0-9]+)*$'`)
		table.Check("languages_direction_check", oneOf("direction", models.Directions()...))
	})
	if err != nil {
		return err
	}

	return db.Table(tables.Languages).Insert(ctx,
		db.Values{"code": languageArabic, "name": "Arabic", "direction": string(models.RightToLeft)},
		db.Values{"code": languageMalay, "name": "Malay", "direction": string(models.LeftToRight)},
		db.Values{"code": languageEnglish, "name": "English", "direction": string(models.LeftToRight)},
	)
}

func createScriptsTable(ctx context.Context) error {
	err := schema.Create(ctx, tables.Scripts, func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name")
		table.Text("direction").Default(string(models.LeftToRight))

		table.Check("scripts_code_check", `code ~ '^[A-Z][a-z]{3}$'`)
		table.Check("scripts_direction_check", oneOf("direction", models.Directions()...))
	})
	if err != nil {
		return err
	}

	return db.Table(tables.Scripts).Insert(ctx,
		db.Values{"code": "Arab", "name": "Arabic", "direction": string(models.RightToLeft)},
		db.Values{"code": "Latn", "name": "Latin", "direction": string(models.LeftToRight)},
	)
}

func createPartsOfSpeechTable(ctx context.Context) error {
	err := schema.Create(ctx, tables.PartsOfSpeech, func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name_en")
		table.Text("name_ms")
		table.Text("name_ar")
	})
	if err != nil {
		return err
	}

	return db.Table(tables.PartsOfSpeech).Insert(ctx,
		db.Values{"code": "noun", "name_en": "Noun", "name_ms": "Kata nama", "name_ar": "اِسْم"},
		db.Values{"code": "verb", "name_en": "Verb", "name_ms": "Kata kerja", "name_ar": "فِعْل"},
		db.Values{"code": "particle", "name_en": "Particle", "name_ms": "Huruf", "name_ar": "حَرْف"},
		db.Values{"code": "adjective", "name_en": "Adjective", "name_ms": "Kata sifat", "name_ar": "صِفَة"},
		db.Values{"code": "phrase", "name_en": "Phrase", "name_ms": "Ungkapan", "name_ar": "عِبَارَة"},
	)
}

func createRelationTypesTable(ctx context.Context) error {
	err := schema.Create(ctx, tables.RelationTypes, func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name")
		table.Boolean("is_symmetric")
	})
	if err != nil {
		return err
	}

	return db.Table(tables.RelationTypes).Insert(ctx,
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
