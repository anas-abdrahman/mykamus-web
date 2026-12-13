use laravel::head::schema::Thing;
use laravel::head::{self, Head, ImageType, OgImage, Robots, TwitterCard};
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use serde::Serialize;

use crate::dictionary::{self, Language};
use crate::http::{og_image, openapi};

const PAGE_SIZE: usize = 30;

#[laravel::query]
pub struct Search {
    #[default]
    query: String,
    language: Option<String>,
    offset: Option<usize>,
}

#[derive(Serialize)]
struct Alternative {
    code: &'static str,
    label: &'static str,
    count: usize,
}

pub async fn index(Query(search): Query<Search>) -> laravel::Result<Page> {
    let dictionary = dictionary::get().await?;
    let query = search.query.trim().to_string();
    let language = if query.is_empty() && search.language.is_none() {
        Language::Arabic
    } else {
        pick_language(&query, search.language.as_deref())
    };

    if query.is_empty() {
        head::merge(
            Head::new()
                .exact_title("MyKamus — Arabic · Malay · English Dictionary")
                // Lets Google show a search box for the site in its results.
                .schema(
                    Thing::new("WebSite")
                        .set("name", "MyKamus")
                        .set("url", format!("{}/", base_url()))
                        .set(
                            "potentialAction",
                            Thing::new("SearchAction")
                                .set("target", format!("{}/?query={{search_term_string}}", base_url()))
                                .set("query-input", "required name=search_term_string"),
                        ),
                ),
        );
    } else {
        head::merge(Head::new().title(&query).robots([Robots::NoIndex, Robots::Follow]));
    }

    let (results, result_count) = if query.is_empty() {
        (Vec::new(), 0)
    } else {
        dictionary.search(&query, language, 0, PAGE_SIZE)
    };
    let next_offset = (PAGE_SIZE < result_count).then_some(PAGE_SIZE);
    let alternatives = if query.is_empty() || result_count > 0 {
        Vec::new()
    } else {
        other_languages(&dictionary, &query, language)
    };
    let suggestions = if query.is_empty() || result_count > 0 {
        Vec::new()
    } else {
        dictionary.did_you_mean(&query, language, 3)
    };

    Ok(inertia::render(
        "Home",
        props! {
            language => language.code(),
            query,
            results,
            result_count,
            next_offset,
            alternatives,
            suggestions,
        },
    ))
}

pub async fn show(Params(slug): Params<String>) -> laravel::Result<Page> {
    let id = slug
        .split('-')
        .next()
        .and_then(|id| id.parse::<u32>().ok())
        .or_abort(404)?;
    let dictionary = dictionary::get().await?;
    let entry = dictionary.find(id).or_abort(404)?;

    let word = if entry.form.is_empty() {
        entry.arabic.clone()
    } else {
        format!("{} : {}", entry.arabic, entry.form)
    };
    head::merge(
        Head::new()
            .title(format!("{word} — {}", entry.malay))
            .description(format!("{word} — Malay: {}. English: {}.", entry.malay, entry.english))
            .og_image(share_card(
                &format!("/og/{}", entry.slug),
                &format!("{word}: {} in Malay, {} in English", entry.malay, entry.english),
            ))
            .twitter_card(TwitterCard::SummaryLargeImage)
            // The word as a dictionary entry, so search engines understand what the page is.
            .schema(
                Thing::new("DefinedTerm")
                    .set("name", &word)
                    .set(
                        "description",
                        format!("Malay: {}. English: {}.", entry.malay, entry.english),
                    )
                    .set("inLanguage", "ar")
                    .set("url", format!("{}/word/{}", base_url(), entry.slug))
                    .set(
                        "inDefinedTermSet",
                        Thing::new("DefinedTermSet")
                            .set("name", "MyKamus Arabic–Malay–English dictionary")
                            .set("url", format!("{}/", base_url())),
                    ),
            ),
    );

    Ok(inertia::render("Word", props! { entry }))
}

#[laravel::query]
pub struct FavoritesTab {
    #[default]
    tab: String,
}

pub async fn saved(Query(input): Query<FavoritesTab>) -> Page {
    head::merge(Head::new().title("Favorites").robots([Robots::NoIndex, Robots::Follow]));

    inertia::render(
        "Favorites",
        props! { tab => if input.tab == "history" { "history" } else { "favorites" } },
    )
}

pub async fn about() -> Page {
    head::merge(Head::new().title("About"));

    inertia::render("About", props! {})
}

pub async fn privacy() -> Page {
    head::merge(
        Head::new()
            .title("Privacy Policy")
            .description("What the MyKamus Android app and website collect, and why."),
    );

    inertia::render("Privacy", props! {})
}

/// A different word every time, for the "Random" shortcut.
pub async fn random() -> laravel::Result<Redirect> {
    let seed = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .map_or(0, |elapsed| elapsed.as_nanos() as u64);

    let dictionary = dictionary::get().await?;

    Ok(Redirect::to(format!("/word/{}", dictionary.random(seed).slug)))
}

pub async fn developers() -> Page {
    head::merge(
        Head::new()
            .title("Free dictionary API")
            .description("A free, key-less JSON API for the MyKamus Arabic–Malay–English dictionary: search, suggestions, translation and spell-check."),
    );

    inertia::render(
        "Developers",
        props! { spec => openapi::spec(&base_url()), base_url => base_url() },
    )
}

pub async fn sitemap_index() -> laravel::Result<Response> {
    let pages = dictionary::get().await?.len().div_ceil(SITEMAP_SIZE);
    let base = base_url();

    let mut xml = String::from(
        "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<sitemapindex xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n",
    );
    for page in 1..=pages {
        xml.push_str(&format!("<sitemap><loc>{base}/sitemap/{page}</loc></sitemap>\n"));
    }
    xml.push_str("</sitemapindex>\n");

    Ok(xml_response(xml))
}

pub async fn sitemap(Params(page): Params<usize>) -> laravel::Result<Response> {
    let dictionary = dictionary::get().await?;
    let start = page.saturating_sub(1) * SITEMAP_SIZE;
    let base = base_url();

    (page > 0 && start < dictionary.len()).then_some(()).or_abort(404)?;

    let mut xml = String::from(
        "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n",
    );
    if page == 1 {
        xml.push_str(&format!("<url><loc>{base}/</loc></url>\n"));
    }
    for id in dictionary.slugs(start, SITEMAP_SIZE) {
        xml.push_str(&format!("<url><loc>{base}/word/{id}</loc></url>\n"));
    }
    xml.push_str("</urlset>\n");

    Ok(xml_response(xml))
}

const SITEMAP_SIZE: usize = 40_000;

/// The picture other apps show when a link is shared.
pub(crate) fn share_card(path: &str, description: &str) -> OgImage {
    OgImage::new(format!("{}{path}", base_url()))
        .mime(ImageType::Png)
        .size(og_image::WIDTH, og_image::HEIGHT)
        .alt(description)
}

/// The share picture of one word, drawn on demand and then kept.
pub async fn share_picture(Params(slug): Params<String>) -> laravel::Result<Response> {
    let id = slug
        .split('-')
        .next()
        .and_then(|id| id.parse::<u32>().ok())
        .or_abort(404)?;
    let entry = dictionary::get().await?.find(id).cloned().or_abort(404)?;

    // Drawing takes a moment of CPU, so it runs away from the server's request threads.
    let picture = tokio::task::spawn_blocking(move || og_image::for_entry(&entry))
        .await
        .ok()
        .flatten()
        .or_abort(500)?;

    Ok(png_response(&picture))
}

/// The share picture of the whole site.
pub async fn share_picture_of_site() -> laravel::Result<Response> {
    let picture = og_image::for_site().or_abort(500)?;

    Ok(png_response(&picture))
}

fn png_response(picture: &[u8]) -> Response {
    picture
        .to_vec()
        .into_response()
        .with_header("content-type", "image/png")
        .with_header("cache-control", "public, max-age=86400")
}

pub(super) fn base_url() -> String {
    std::env::var("APP_URL")
        .unwrap_or_default()
        .trim_end_matches('/')
        .to_string()
}

/// Loads the visitor counter (Umami) when `UMAMI_SCRIPT_URL` and `UMAMI_WEBSITE_ID` are set; otherwise does nothing.
pub async fn analytics_script() -> Response {
    let source = std::env::var("UMAMI_SCRIPT_URL").unwrap_or_default();
    let website = std::env::var("UMAMI_WEBSITE_ID").unwrap_or_default();

    let script = if source.is_empty() || website.is_empty() {
        "/* no visitor counter set up */".to_string()
    } else {
        format!(
            "(function(){{var s=document.createElement('script');s.defer=true;s.src={};s.setAttribute('data-website-id',{});document.head.appendChild(s);}})();",
            serde_json::Value::String(source),
            serde_json::Value::String(website),
        )
    };

    script
        .into_response()
        .with_header("content-type", "text/javascript; charset=utf-8")
        .with_header("cache-control", "public, max-age=3600")
}

fn xml_response(xml: String) -> Response {
    xml.into_response()
        .with_header("content-type", "application/xml; charset=utf-8")
}

/// The other languages in which the same text does match, offered when the chosen one finds nothing.
fn other_languages(dictionary: &dictionary::Dictionary, query: &str, current: Language) -> Vec<Alternative> {
    [
        (Language::Arabic, "Arab"),
        (Language::Malay, "Melayu"),
        (Language::English, "English"),
    ]
    .into_iter()
    .filter(|(language, _)| *language != current)
    .map(|(language, label)| Alternative {
        code: language.code(),
        label,
        count: dictionary.search(query, language, 0, 0).1,
    })
    .filter(|alternative| alternative.count > 0)
    .collect()
}

fn pick_language(query: &str, requested: Option<&str>) -> Language {
    if dictionary::is_arabic(query) {
        return Language::Arabic;
    }

    requested.and_then(Language::parse).unwrap_or(Language::Malay)
}
