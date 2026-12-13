use laravel::db::Transaction;

/// Every change to an entry: the drafts on their way to visitors, and the history of what was published.
pub async fn migrate(tx: &mut Transaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("entry_revisions", |table| {
            table.id();

            table.foreign_id("entry_id").references("entries").cascade_on_delete();
            table.text("arabic");
            table.text("form");
            table.text("malay");
            table.text("english");
            table.boolean("hidden").default(false);
            table.text("note").nullable();

            table.string("status").default("draft").index();
            // Counts up with every publication; apps ask for what came after the version they have. The copy kept of how an
            // entry was before its first change has none.
            table.big_integer("version").nullable().unique();

            table.foreign_id("author_id").references("users").restrict_on_delete();
            table.foreign_id("reviewer_id").nullable().references("users").restrict_on_delete();
            table.foreign_id("publisher_id").nullable().references("users").restrict_on_delete();
            table.timestamps();

            table.index(["entry_id", "status"]);
        })
        .await
}
