use laravel::auth::Authenticated;
use laravel::prelude::*;

use crate::actions::corrections::{self, Correction};
use crate::models::{DictionaryPolicy, User};

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Params(entry_id): Params<i64>,
    Valid(correction): Valid<Correction>,
) -> laravel::Result<Redirect> {
    user.authorize(DictionaryPolicy::edit, ()).await?;
    corrections::save_draft(&user, entry_id, correction).await?;

    Ok(Redirect::back())
}

pub async fn destroy(Authenticated(user): Authenticated<User>, Params(id): Params<u64>) -> laravel::Result<Redirect> {
    user.authorize(DictionaryPolicy::edit, ()).await?;
    corrections::discard(corrections::unpublished(id).await?).await?;

    Ok(Redirect::back())
}
