use laravel::Application;
use laravel::foundation::ApplicationBuilder;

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
}

pub fn create() -> Application {
    configure().create()
}
