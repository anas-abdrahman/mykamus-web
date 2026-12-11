use laravel::head::{self, Head, Robots};
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use serde::Serialize;

use crate::dictionary::{self, Entry, Language};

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

#[derive(Serialize)]
pub struct Results<'a> {
    pub results: Vec<&'a Entry>,
    pub next_offset: Option<usize>,
}

pub async fn index(Query(search): Query<Search>) -> Page {
    let dictionary = dictionary::get();
    let query = search.query.trim().to_string();
    let language = if query.is_empty() && search.language.is_none() {
        Language::Arabic
    } else {
        pick_language(&query, search.language.as_deref())
    };

    if query.is_empty() {
        head::merge(Head::new().exact_title("MyKamus — Arabic · Malay · English Dictionary"));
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
        other_languages(&query, language)
    };
    let suggestions = if query.is_empty() || result_count > 0 {
        Vec::new()
    } else {
        dictionary.did_you_mean(&query, language, 3)
    };

    inertia::render(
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
    )
}

/// The next page of a search, for "load more".
pub async fn more_results(Query(search): Query<Search>) -> Json<Results<'static>> {
    let query = search.query.trim();
    let language = pick_language(query, search.language.as_deref());
    let offset = search.offset.unwrap_or(0);

    let (results, result_count) = if query.is_empty() {
        (Vec::new(), 0)
    } else {
        dictionary::get().search(query, language, offset, PAGE_SIZE)
    };
    let next_offset = (offset + PAGE_SIZE < result_count).then_some(offset + PAGE_SIZE);

    Json(Results { results, next_offset })
}

pub async fn show(Params(slug): Params<String>) -> laravel::Result<Page> {
    let id = slug
        .split('-')
        .next()
        .and_then(|id| id.parse::<u32>().ok())
        .or_abort(404)?;
    let entry = dictionary::get().find(id).or_abort(404)?;

    let word = if entry.form.is_empty() {
        entry.arabic.clone()
    } else {
        format!("{} : {}", entry.arabic, entry.form)
    };
    head::merge(
        Head::new()
            .title(format!("{word} — {}", entry.malay))
            .description(format!("{word} — Malay: {}. English: {}.", entry.malay, entry.english)),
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

#[laravel::query]
pub struct Suggest {
    #[default]
    query: String,
    language: Option<String>,
}

pub async fn suggest(Query(input): Query<Suggest>) -> Json<Vec<String>> {
    let query = input.query.trim();
    let language = pick_language(query, input.language.as_deref());

    if query.chars().count() < 2 {
        return Json(Vec::new());
    }

    Json(dictionary::get().suggest(query, language, 8))
}

#[laravel::query]
pub struct Ids {
    #[default]
    ids: String,
}

pub async fn entries(Query(input): Query<Ids>) -> Json<Vec<Entry>> {
    let ids: Vec<u32> = input
        .ids
        .split(',')
        .filter_map(|id| id.trim().parse().ok())
        .take(200)
        .collect();

    Json(dictionary::get().find_many(&ids).into_iter().cloned().collect())
}

pub async fn sitemap_index() -> Response {
    let pages = dictionary::get().len().div_ceil(SITEMAP_SIZE);
    let base = base_url();

    let mut xml = String::from(
        "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<sitemapindex xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n",
    );
    for page in 1..=pages {
        xml.push_str(&format!("<sitemap><loc>{base}/sitemap/{page}</loc></sitemap>\n"));
    }
    xml.push_str("</sitemapindex>\n");

    xml_response(xml)
}

pub async fn sitemap(Params(page): Params<usize>) -> laravel::Result<Response> {
    let dictionary = dictionary::get();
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

fn base_url() -> String {
    std::env::var("APP_URL")
        .unwrap_or_default()
        .trim_end_matches('/')
        .to_string()
}

fn xml_response(xml: String) -> Response {
    xml.into_response()
        .with_header("content-type", "application/xml; charset=utf-8")
}

/// The other languages in which the same text does match, offered when the chosen one finds nothing.
fn other_languages(query: &str, current: Language) -> Vec<Alternative> {
    let dictionary = dictionary::get();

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
