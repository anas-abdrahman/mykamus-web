use laravel::auth::Authenticated;
use laravel::prelude::*;

use crate::actions::corrections;
use crate::models::{DictionaryPolicy, User};

pub async fn store(Authenticated(user): Authenticated<User>, Params(id): Params<u64>) -> laravel::Result<Redirect> {
    user.authorize(DictionaryPolicy::review, ()).await?;
    corrections::review(&user, corrections::unpublished(id).await?).await?;

    Ok(Redirect::back())
}
