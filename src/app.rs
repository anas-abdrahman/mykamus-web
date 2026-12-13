use laravel::Application;
use laravel::foundation::ApplicationBuilder;
use laravel::head::{Head, OgType, Robots, TwitterCard};
use laravel::http::middleware::Throttle;
use laravel::model;

use crate::dictionary::Published;
use crate::models::User;
use crate::routes;

laravel::db::migrations!(fn migrations = "database/migrations");

pub fn configure() -> ApplicationBuilder {
    Application::configure()
        .with_migrations(migrations())
        .with_schema(laravel::db::schema!("database/schema"))
        .with_auth(|auth, _| {
            auth.session::<model::Users<User>>();
        })
        .with_services(|app| {
            app.singleton(async |_| Published::load().await);
        })
        .with_routing(|routing, _| {
            // The dictionary is public and read-only, so its pages run without sessions or cookies.
            // Only the admin pages, for the people who correct it, are in the web group.
            routing.web(routes::admin::routes).routes(routes::web::routes).api(routes::api::routes).channels(routes::channels::routes).health("/up");
        })
        .with_middleware(|middleware, _| {
            // The site runs behind a reverse proxy (Docker networks use these private ranges): trust it, so the visitor's
            // own address is used for the rate limit and links start with https.
            middleware.trust_proxies(["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"]);
            middleware.append(crate::http::middleware::NeverCacheMissing);
            // Generous for a person typing (one suggestion request per pause), a ceiling for scripts.
            middleware.api(|api| {
                api.append(Throttle::per_minute(120));
            });
        })
        .with_head(|head, config| {
            head.defaults(
                Head::new()
                    .title_template("%s — MyKamus")
                    .description("Free online Arabic–Malay–English dictionary with more than 79,000 entries. Search in three languages, with diacritics and pronunciation.")
                    .canonical()
                    .og_type(OgType::Website)
                    .og_image(crate::http::handlers::kamus::share_card("/og", "MyKamus: Arabic, Malay and English dictionary"))
                    .twitter_card(TwitterCard::SummaryLargeImage)
                    .og_site_name(&config.app.name),
            );
            head.errors(Head::new().robots([Robots::NoIndex, Robots::Follow]));
        })
}

pub fn create() -> Application {
    configure().create()
}
