use laravel::prelude::*;

use crate::http::handlers::kamus;

pub fn routes(route: &mut Router) {
    route.get("/suggest", kamus::suggest);
    route.get("/search", kamus::more_results);
    route.get("/entries", kamus::entries);
}
