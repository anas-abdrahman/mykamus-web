use std::collections::HashMap;

use laravel::auth::Authenticated;
use laravel::inertia::{Page, props};
use laravel::prelude::*;
use serde::Serialize;

use super::private_page;
use crate::actions::corrections::{self, Correction};
use crate::dictionary::{self, Language};
use crate::models::{DictionaryEntry, DictionaryPolicy, EntryRevision, RevisionStatus, User};

const RESULTS: usize = 40;

/// One line of the search results.
#[derive(Serialize)]
struct Found {
    id: i64,
    arabic: String,
    malay: String,
    english: String,
}

#[laravel::query]
pub struct EntrySearch {
    #[default]
    query: String,
    language: Option<String>,
}

/// Search for a word to correct, and see what is still waiting.
pub async fn index(Query(search): Query<EntrySearch>) -> laravel::Result<Page> {
    let query = search.query.trim().to_string();
    let language = if dictionary::is_arabic(&query) {
        Language::Arabic
    } else {
        search
            .language
            .as_deref()
            .and_then(Language::parse)
            .unwrap_or(Language::Malay)
    };
    let results = find_entries(&query, language).await?;

    let waiting = EntryRevision::query()
        .filter(EntryRevision::status.ne(RevisionStatus::Published))
        .order_by(EntryRevision::updated_at.desc())
        .limit(100)
        .get()
        .await?;
    let published_count = EntryRevision::query()
        .filter(EntryRevision::version.is_not_null())
        .count()
        .await?;

    Ok(private_page(
        "admin/Entries",
        "Admin",
        props! {
            query,
            language => language.code(),
            results,
            waiting,
            published_count,
        },
    ))
}

/// The empty form for a word the dictionary does not have yet.
pub async fn create() -> Page {
    private_page(
        "admin/Entry",
        "Perkataan baru",
        props! {
            id => None::<i64>,
            entry => None::<DictionaryEntry>,
            open => None::<EntryRevision>,
            history => Vec::<EntryRevision>::new(),
            people => HashMap::<String, String>::new(),
        },
    )
}

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(correction): Valid<Correction>,
) -> laravel::Result<Redirect> {
    user.authorize(DictionaryPolicy::edit, ()).await?;
    let id = corrections::add_word(&user, correction).await?;

    Ok(Redirect::to(format!("/admin/entries/{id}")))
}

/// One entry: what the dictionary holds now, the open correction and the history.
pub async fn show(Params(id): Params<i64>) -> laravel::Result<Page> {
    let entry = DictionaryEntry::find(id).await?.or_abort(404)?;

    let mut history: Vec<EntryRevision> = EntryRevision::query()
        .filter(EntryRevision::entry_id.eq(id))
        .get()
        .await?
        .into_iter()
        .collect();
    let open = history
        .iter()
        .position(|revision| revision.status != RevisionStatus::Published)
        .map(|index| history.remove(index));
    // Newest first; the copy of the original has no version and comes last.
    history.sort_by_key(|revision| std::cmp::Reverse(revision.version));

    Ok(private_page(
        "admin/Entry",
        format!("Entri {id}"),
        props! {
            id,
            entry,
            open,
            history,
            people => names().await?,
        },
    ))
}

/// A number finds the entry with that id, including one that is hidden from visitors.
async fn find_entries(query: &str, language: Language) -> laravel::Result<Vec<Found>> {
    if query.is_empty() {
        return Ok(Vec::new());
    }

    if let Ok(id) = query.parse::<i64>() {
        let entry = DictionaryEntry::find(id).await?;

        return Ok(entry
            .into_iter()
            .map(|entry| Found {
                id: entry.id,
                arabic: entry.arabic,
                malay: entry.malay,
                english: entry.english,
            })
            .collect());
    }

    let dictionary = dictionary::get().await?;
    let (entries, _) = dictionary.search(query, language, 0, RESULTS);

    Ok(entries
        .into_iter()
        .map(|entry| Found {
            id: i64::from(entry.id),
            arabic: entry.arabic.clone(),
            malay: entry.malay.clone(),
            english: entry.english.clone(),
        })
        .collect())
}

/// Staff names by id, to show who wrote and published each revision.
async fn names() -> laravel::Result<HashMap<String, String>> {
    Ok(User::query()
        .get()
        .await?
        .into_iter()
        .map(|person| (person.id.to_string(), person.name.clone()))
        .collect())
}
