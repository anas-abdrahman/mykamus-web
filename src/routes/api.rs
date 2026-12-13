use laravel::prelude::*;

use crate::http::handlers::api_v1;

pub fn routes(route: &mut Router) {
    route.prefix("/v1").group(|route| {
        route.get("/search", api_v1::search);
        route.get("/words", api_v1::batch);
        route.get("/words/{id}", api_v1::show);
        route.get("/suggest", api_v1::suggest);
        route.get("/translate", api_v1::translate);
        route.get("/spellcheck", api_v1::spellcheck);
        route.get("/random", api_v1::random);
        route.get("/stats", api_v1::stats);
        route.get("/changes", api_v1::changes);
        route.get("/openapi.json", api_v1::spec);
    });
}
