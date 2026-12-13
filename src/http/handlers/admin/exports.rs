use laravel::auth::Authenticated;
use laravel::prelude::*;

use crate::models::{DictionaryPolicy, EntryRevision, User};

/// Every correction as one file, to keep a copy away from the server.
pub async fn show(Authenticated(user): Authenticated<User>) -> laravel::Result<Response> {
    user.authorize(DictionaryPolicy::edit, ()).await?;

    let revisions: Vec<EntryRevision> = EntryRevision::query()
        .order_by(EntryRevision::id.asc())
        .get()
        .await?
        .into_iter()
        .collect();

    Ok(serde_json::to_string_pretty(&revisions)?
        .into_response()
        .with_header("content-type", "application/json; charset=utf-8")
        .with_header(
            "content-disposition",
            "attachment; filename=\"mykamus-corrections.json\"",
        ))
}
