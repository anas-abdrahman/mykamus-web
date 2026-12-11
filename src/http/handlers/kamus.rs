use laravel::prelude::*;
use laravel::view::View;
use serde::Serialize;

use crate::dictionary::{self, Entry, Language};

const PAGE_SIZE: usize = 30;

#[laravel::query]
pub struct Search {
    #[default]
    q: String,
    l: Option<String>,
    offset: Option<usize>,
    fragment: Option<String>,
}

#[derive(Serialize)]
struct Alternative {
    code: &'static str,
    label: &'static str,
    count: usize,
}

#[derive(Serialize)]
struct Home<'a> {
    q: String,
    lang: &'static str,
    searched: bool,
    results: Vec<&'a Entry>,
    more_offset: Option<usize>,
    count: usize,
    alternatives: Vec<Alternative>,
    suggestions: Vec<String>,
    total: usize,
}

pub async fn index(Query(search): Query<Search>) -> View {
    let dictionary = dictionary::get();
    let q = search.q.trim().to_string();
    let language = if q.is_empty() && search.l.is_none() { Language::Arabic } else { pick_language(&q, search.l.as_deref()) };
    let offset = search.offset.unwrap_or(0);

    let (results, count) = if q.is_empty() {
        (Vec::new(), 0)
    } else {
        dictionary.search(&q, language, offset, PAGE_SIZE)
    };

    let alternatives = if q.is_empty() || count > 0 { Vec::new() } else { other_languages(&q, language) };

    let suggestions = if q.is_empty() || count > 0 { Vec::new() } else { dictionary.did_you_mean(&q, language, 3) };

    let page = Home {
        searched: !q.is_empty(),
        more_offset: (offset + PAGE_SIZE < count).then_some(offset + PAGE_SIZE),
        count,
        alternatives,
        suggestions,
        total: dictionary.len(),
        lang: language.code(),
        results,
        q,
    };

    view("home", page).fragment_if(search.fragment.as_deref() == Some("results"), "results")
}

pub async fn show(Params(slug): Params<String>) -> laravel::Result<View> {
    let id = slug.split('-').next().and_then(|id| id.parse::<u32>().ok()).or_abort(404)?;
    let entry = dictionary::get().find(id).or_abort(404)?;

    Ok(view("word", data! { entry, canonical => format!("/word/{}", entry.slug) }))
}

pub async fn saved() -> View {
    view("saved", ())
}

pub async fn about() -> View {
    view("about", ())
}

#[laravel::query]
pub struct Suggest {
    #[default]
    q: String,
    l: Option<String>,
}

pub async fn suggest(Query(input): Query<Suggest>) -> Json<Vec<String>> {
    let q = input.q.trim();
    let language = pick_language(q, input.l.as_deref());

    if q.chars().count() < 2 {
        return Json(Vec::new());
    }

    Json(dictionary::get().suggest(q, language, 8))
}

#[laravel::query]
pub struct Ids {
    #[default]
    ids: String,
}

pub async fn entries(Query(input): Query<Ids>) -> Json<Vec<Entry>> {
    let ids: Vec<u32> = input.ids.split(',').filter_map(|id| id.trim().parse().ok()).take(200).collect();

    Json(dictionary::get().find_many(&ids).into_iter().cloned().collect())
}

pub async fn sitemap_index() -> Response {
    let pages = dictionary::get().len().div_ceil(SITEMAP_SIZE);
    let base = base_url();

    let mut xml = String::from("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<sitemapindex xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n");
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

    let mut xml = String::from("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n");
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
    std::env::var("APP_URL").unwrap_or_default().trim_end_matches('/').to_string()
}

fn xml_response(xml: String) -> Response {
    xml.into_response().with_header("content-type", "application/xml; charset=utf-8")
}

/// The other languages in which the same text does match, offered when the chosen one finds nothing.
fn other_languages(q: &str, current: Language) -> Vec<Alternative> {
    let dictionary = dictionary::get();

    [(Language::Arabic, "Arab"), (Language::Malay, "Melayu"), (Language::English, "English")]
        .into_iter()
        .filter(|(language, _)| *language != current)
        .map(|(language, label)| Alternative { code: language.code(), label, count: dictionary.search(q, language, 0, 0).1 })
        .filter(|alternative| alternative.count > 0)
        .collect()
}

fn pick_language(q: &str, requested: Option<&str>) -> Language {
    if dictionary::is_arabic(q) {
        return Language::Arabic;
    }

    requested.and_then(Language::parse).unwrap_or(Language::Malay)
}
