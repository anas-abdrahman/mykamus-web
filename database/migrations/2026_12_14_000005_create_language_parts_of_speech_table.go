package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLanguagePartsOfSpeechTable(ctx context.Context) error {
	if err := createSchema(ctx, "language"); err != nil {
		return err
	}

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
