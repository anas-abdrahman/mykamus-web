use laravel::db::Transaction;

/// The dictionary itself. Ids are those of the shipped dictionary, so bookmarks in the apps keep pointing at their words.
pub async fn migrate(tx: &mut Transaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("entries", |table| {
            table.big_integer("id").primary();
            table.text("arabic");
            // The spelling without diacritics that came with the shipped dictionary, used to find a word.
            table.text("arabic_search");
            table.text("form");
            table.text("malay");
            table.text("english");
            table.boolean("hidden").default(false);
            table.timestamps();
        })
        .await
}
