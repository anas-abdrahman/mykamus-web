use laravel::auth::Authenticated;
use laravel::container::Inject;
use laravel::prelude::*;

use crate::actions::corrections;
use crate::dictionary::Published;
use crate::models::{DictionaryPolicy, User};

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Params(id): Params<u64>,
    published: Inject<Published>,
) -> laravel::Result<Redirect> {
    user.authorize(DictionaryPolicy::edit, ()).await?;
    corrections::publish(&user, corrections::unpublished(id).await?, &published).await?;

    Ok(Redirect::back())
}
