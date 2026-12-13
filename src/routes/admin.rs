use laravel::auth::{Authenticate, RedirectIfAuthenticated};
use laravel::inertia;
use laravel::prelude::*;

use crate::http::handlers::admin::{entries, exports, publications, reviews, revisions, sessions};
use crate::http::middleware::HandleAdminRequests;

/// The pages where the dictionary is corrected. Sessions and CSRF protection come from the `web` group.
pub fn routes(route: &mut Router) {
    route
        .prefix("/admin")
        .middleware(inertia::middleware(HandleAdminRequests))
        .group(|route| {
            route.middleware(RedirectIfAuthenticated).group(|route| {
                route.get("/login", sessions::create);
                route.post("/login", sessions::store);
            });

            route.middleware(Authenticate).group(|route| {
                route.post("/logout", sessions::destroy);
                route.get("/", entries::index);
                route.get("/new", entries::create);
                route.post("/entries", entries::store);
                route.get("/entries/{id}", entries::show);
                route.post("/entries/{id}/revision", revisions::store);
                route.post("/revisions/{id}/review", reviews::store);
                route.post("/revisions/{id}/publish", publications::store);
                route.post("/revisions/{id}/discard", revisions::destroy);
                route.get("/export", exports::show);
            });
        });
}
