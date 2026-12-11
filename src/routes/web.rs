use laravel::prelude::*;

use crate::http::handlers::kamus;

pub fn routes(route: &mut Router) {
    route.get("/", kamus::index);
    route.get("/word/{slug}", kamus::show);
    route.get("/favorites", kamus::saved);
    route.get("/about", kamus::about);
    route.get("/sitemap.xml", kamus::sitemap_index);
    route.get("/sitemap/{page}", kamus::sitemap);

    route.fallback(async || laravel::abort(404));
}
