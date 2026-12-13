use laravel::auth::Authorizable;
use laravel::inertia::{self, Props, props};
use laravel::prelude::*;
use serde::Serialize;

use crate::models::{DictionaryPolicy, Role, User};

/// Shares who is signed in, and what they may do, with every admin page.
pub struct HandleAdminRequests;

#[derive(Serialize)]
struct Staff {
    name: String,
    role: Role,
    can_edit: bool,
}

impl inertia::Middleware for HandleAdminRequests {
    async fn share(&self, request: &Request) -> laravel::Result<Props> {
        let user: Option<User> = request.user().await?;
        let staff = match user {
            Some(user) => Some(Staff {
                can_edit: user.can(DictionaryPolicy::edit, ()).await?,
                name: user.name,
                role: user.role,
            }),
            None => None,
        };

        Ok(props! { staff })
    }

    fn error_page(&self) -> Option<&str> {
        Some("Error")
    }
}
