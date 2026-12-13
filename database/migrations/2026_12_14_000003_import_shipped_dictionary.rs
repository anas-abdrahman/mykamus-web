use laravel::db::Transaction;

/// Fills `entries` once from the file the dictionary used to be read from.
pub async fn migrate(_tx: &mut Transaction<'_>) -> laravel::Result<()> {
    crate::dictionary::import::run().await
}
