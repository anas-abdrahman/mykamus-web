use laravel::inertia;
use laravel::prelude::*;

use crate::http::handlers::kamus;
use crate::http::middleware::HandleInertiaRequests;

pub fn routes(route: &mut Router) {
    route.get("/sitemap.xml", kamus::sitemap_index);
    route.get("/sitemap/{page}", kamus::sitemap);

    route
        .middleware(inertia::middleware(HandleInertiaRequests))
        .group(|route| {
            route.get("/", kamus::index);
            route.get("/word/{slug}", kamus::show);
            route.get("/favorites", kamus::saved);
            route.get("/about", kamus::about);

            route.fallback(async || laravel::abort(404));
        });
}
