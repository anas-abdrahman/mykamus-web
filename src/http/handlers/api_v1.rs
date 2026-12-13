//! The public, key-less JSON API (`/api/v1`). Every endpoint is read-only; `openapi.rs` describes them for developers.

use std::time::{SystemTime, UNIX_EPOCH};

use laravel::prelude::*;
use serde::Serialize;

use super::kamus::base_url;
use crate::dictionary::{self, Entry, Language};
use crate::http::openapi;
use crate::models::{EntryRevision, RevisionStatus};

const SEARCH_DEFAULT_LIMIT: usize = 20;
const SEARCH_MAX_LIMIT: usize = 100;
const SUGGEST_DEFAULT_LIMIT: usize = 8;
const SUGGEST_MAX_LIMIT: usize = 20;
const TRANSLATE_LIMIT: usize = 10;
const WORDS_MAX_IDS: usize = 100;

const ONE_HOUR: u32 = 3600;
const CHANGES_PER_PAGE: u64 = 500;
const ONE_MINUTE: u32 = 60;
const FIVE_MINUTES: u32 = 300;

/// An entry as the API returns it: the dictionary fields plus the address of its page.
#[derive(Serialize)]
struct Word<'a> {
    #[serde(flatten)]
    entry: &'a Entry,
    url: String,
}

fn word(entry: &Entry) -> Word<'_> {
    Word {
        url: format!("{}/word/{}", base_url(), entry.slug),
        entry,
    }
}

fn words<'a>(entries: impl IntoIterator<Item = &'a Entry>) -> Vec<Word<'a>> {
    entries.into_iter().map(word).collect()
}

fn cached<T: Serialize>(body: T, seconds: u32) -> Response {
    Json(body)
        .into_response()
        .with_header("cache-control", format!("public, max-age={seconds}"))
}

fn fresh<T: Serialize>(body: T) -> Response {
    Json(body).into_response().with_header("cache-control", "no-store")
}

fn required_query(text: &str) -> laravel::Result<&str> {
    let query = text.trim();

    if query.is_empty() {
        laravel::abort!(422, "The `query` parameter is required.");
    }

    Ok(query)
}

/// The language the caller asked for, or a guess from the script of the query when they did not say.
fn language_of(query: &str, requested: Option<&str>) -> laravel::Result<Language> {
    match requested {
        Some(code) => match Language::parse(code) {
            Some(language) => Ok(language),
            None => laravel::abort!(422, "The `language` parameter must be `ar`, `ms` or `en`."),
        },
        None if dictionary::is_arabic(query) => Ok(Language::Arabic),
        None => Ok(Language::Malay),
    }
}

fn text_in(entry: &Entry, language: Language) -> &str {
    match language {
        Language::Arabic => &entry.arabic,
        Language::Malay => &entry.malay,
        Language::English => &entry.english,
    }
}

#[laravel::query]
pub struct SearchParams {
    #[default]
    query: String,
    language: Option<String>,
    limit: Option<usize>,
    offset: Option<usize>,
}

#[derive(Serialize)]
struct SearchResponse<'a> {
    query: &'a str,
    language: &'static str,
    total: usize,
    limit: usize,
    offset: usize,
    next_offset: Option<usize>,
    results: Vec<Word<'a>>,
}

pub async fn search(Query(params): Query<SearchParams>) -> laravel::Result<Response> {
    let query = required_query(&params.query)?;
    let language = language_of(query, params.language.as_deref())?;
    let limit = params.limit.unwrap_or(SEARCH_DEFAULT_LIMIT).clamp(1, SEARCH_MAX_LIMIT);
    let offset = params.offset.unwrap_or(0);

    let dictionary = dictionary::get().await?;
    let (entries, total) = dictionary.search(query, language, offset, limit);

    Ok(cached(
        SearchResponse {
            query,
            language: language.code(),
            total,
            limit,
            offset,
            next_offset: (offset + limit < total).then_some(offset + limit),
            results: words(entries),
        },
        FIVE_MINUTES,
    ))
}

pub async fn show(Params(id): Params<u32>) -> laravel::Result<Response> {
    let dictionary = dictionary::get().await?;
    let entry = dictionary.find(id).or_abort(404)?;

    Ok(cached(word(entry), ONE_HOUR))
}

#[laravel::query]
pub struct IdsParams {
    #[default]
    ids: String,
}

#[derive(Serialize)]
struct WordsResponse<'a> {
    results: Vec<Word<'a>>,
}

pub async fn batch(Query(params): Query<IdsParams>) -> laravel::Result<Response> {
    let ids: Vec<u32> = params
        .ids
        .split(',')
        .filter_map(|id| id.trim().parse().ok())
        .take(WORDS_MAX_IDS)
        .collect();

    if ids.is_empty() {
        laravel::abort!(
            422,
            "The `ids` parameter is required: a comma-separated list of entry ids."
        );
    }

    let dictionary = dictionary::get().await?;

    Ok(cached(
        WordsResponse {
            results: words(dictionary.find_many(&ids)),
        },
        ONE_HOUR,
    ))
}

#[laravel::query]
pub struct SuggestParams {
    #[default]
    query: String,
    language: Option<String>,
    limit: Option<usize>,
}

#[derive(Serialize)]
struct SuggestResponse<'a> {
    query: &'a str,
    language: &'static str,
    suggestions: Vec<String>,
}

pub async fn suggest(Query(params): Query<SuggestParams>) -> laravel::Result<Response> {
    let query = required_query(&params.query)?;
    let language = language_of(query, params.language.as_deref())?;
    let limit = params
        .limit
        .unwrap_or(SUGGEST_DEFAULT_LIMIT)
        .clamp(1, SUGGEST_MAX_LIMIT);

    let suggestions = if query.chars().count() < 2 {
        Vec::new()
    } else {
        dictionary::get().await?.suggest(query, language, limit)
    };

    Ok(cached(
        SuggestResponse {
            query,
            language: language.code(),
            suggestions,
        },
        FIVE_MINUTES,
    ))
}

pub async fn random() -> laravel::Result<Response> {
    let dictionary = dictionary::get().await?;
    let seed = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map_or(0, |elapsed| elapsed.as_nanos() as u64);

    Ok(fresh(word(dictionary.random(seed))))
}

#[laravel::query]
pub struct TranslateParams {
    #[default]
    query: String,
    from: Option<String>,
    #[default]
    to: String,
}

#[derive(Serialize)]
struct Translation<'a> {
    text: &'a str,
    entry: Word<'a>,
}

#[derive(Serialize)]
struct TranslateResponse<'a> {
    query: &'a str,
    from: &'static str,
    to: &'static str,
    translations: Vec<Translation<'a>>,
}

pub async fn translate(Query(params): Query<TranslateParams>) -> laravel::Result<Response> {
    let query = required_query(&params.query)?;
    let from = language_of(query, params.from.as_deref())?;
    let to = language_of("", Some(params.to.as_str()))?;

    if from == to {
        laravel::abort!(422, "The `from` and `to` languages must be different.");
    }

    let mut seen = std::collections::HashSet::new();
    let dictionary = dictionary::get().await?;
    let (entries, _) = dictionary.search(query, from, 0, TRANSLATE_LIMIT * 2);

    let translations = entries
        .into_iter()
        .filter(|entry| !text_in(entry, to).is_empty() && seen.insert(text_in(entry, to).to_lowercase()))
        .take(TRANSLATE_LIMIT)
        .map(|entry| Translation {
            text: text_in(entry, to),
            entry: word(entry),
        })
        .collect();

    Ok(cached(
        TranslateResponse {
            query,
            from: from.code(),
            to: to.code(),
            translations,
        },
        FIVE_MINUTES,
    ))
}

#[derive(Serialize)]
struct SpellcheckResponse<'a> {
    query: &'a str,
    language: &'static str,
    correct: bool,
    suggestions: Vec<String>,
}

pub async fn spellcheck(Query(params): Query<SuggestParams>) -> laravel::Result<Response> {
    let query = required_query(&params.query)?;
    let language = language_of(query, params.language.as_deref())?;
    let dictionary = dictionary::get().await?;

    let correct = dictionary.search(query, language, 0, 1).1 > 0;
    let suggestions = if correct {
        Vec::new()
    } else {
        dictionary.did_you_mean(query, language, 5)
    };

    Ok(cached(
        SpellcheckResponse {
            query,
            language: language.code(),
            correct,
            suggestions,
        },
        FIVE_MINUTES,
    ))
}

#[derive(Serialize)]
struct LanguageInfo {
    code: &'static str,
    name: &'static str,
}

#[derive(Serialize)]
struct Stats {
    entries: usize,
    languages: [LanguageInfo; 3],
    api_version: &'static str,
}

pub async fn stats() -> laravel::Result<Response> {
    let dictionary = dictionary::get().await?;

    Ok(cached(
        Stats {
            entries: dictionary.len(),
            languages: [
                LanguageInfo {
                    code: "ar",
                    name: "Arabic",
                },
                LanguageInfo {
                    code: "ms",
                    name: "Malay",
                },
                LanguageInfo {
                    code: "en",
                    name: "English",
                },
            ],
            api_version: "1",
        },
        ONE_HOUR,
    ))
}

#[laravel::query]
pub struct ChangesParams {
    after: Option<u64>,
}

#[derive(Serialize)]
struct Change {
    version: u64,
    id: i64,
    arabic: String,
    form: String,
    malay: String,
    english: String,
    hidden: bool,
    reviewed: bool,
}

#[derive(Serialize)]
struct ChangesResponse {
    version: u64,
    has_more: bool,
    results: Vec<Change>,
}

/// Corrections published after the version the caller already has, oldest first, so an app can keep its copy current.
pub async fn changes(Query(params): Query<ChangesParams>) -> laravel::Result<Response> {
    let after = params.after.unwrap_or(0);
    let mut revisions = EntryRevision::query()
        .filter(EntryRevision::status.eq(RevisionStatus::Published) & EntryRevision::version.gt(after))
        .order_by(EntryRevision::version.asc())
        .limit(CHANGES_PER_PAGE + 1)
        .get()
        .await?
        .into_iter()
        .collect::<Vec<_>>();
    let has_more = revisions.len() > CHANGES_PER_PAGE as usize;
    revisions.truncate(CHANGES_PER_PAGE as usize);

    let results = revisions
        .into_iter()
        .map(|revision| Change {
            version: revision.version.unwrap_or_default(),
            id: revision.entry_id,
            arabic: revision.arabic,
            form: revision.form,
            malay: revision.malay,
            english: revision.english,
            hidden: revision.hidden,
            reviewed: revision.reviewer_id.is_some(),
        })
        .collect::<Vec<_>>();

    Ok(cached(
        ChangesResponse {
            version: results.last().map_or(after, |change| change.version),
            has_more,
            results,
        },
        ONE_MINUTE,
    ))
}

pub async fn spec() -> Response {
    cached(openapi::spec(&base_url()), ONE_HOUR)
}
