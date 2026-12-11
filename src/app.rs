use laravel::Application;
use laravel::foundation::ApplicationBuilder;
use laravel::head::{Head, OgType, Robots};

use crate::routes;

laravel::db::migrations!(fn migrations = "database/migrations");

pub fn configure() -> ApplicationBuilder {
    Application::configure()
        .with_migrations(migrations())
        .with_schema(laravel::db::schema!("database/schema"))
        .with_routing(|routing, _| {
            // The dictionary is public and read-only, so its pages run without sessions or cookies.
            routing.routes(routes::web::routes).api(routes::api::routes).channels(routes::channels::routes).health("/up");
        })
        .with_head(|head, config| {
            head.defaults(
                Head::new()
                    .title_template("%s — MyKamus")
                    .description("Free online Arabic–Malay–English dictionary with more than 79,000 entries. Search in three languages, with diacritics and pronunciation.")
                    .canonical()
                    .og_type(OgType::Website)
                    .og_site_name(&config.app.name),
            );
            head.errors(Head::new().robots([Robots::NoIndex, Robots::Follow]));
        })
}

pub fn create() -> Application {
    configure().create()
}
