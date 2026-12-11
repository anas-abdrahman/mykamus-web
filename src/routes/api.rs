use laravel::prelude::*;

use crate::http::handlers::kamus;

pub fn routes(route: &mut Router) {
    route.get("/suggest", kamus::suggest);
    route.get("/entries", kamus::entries);
}
