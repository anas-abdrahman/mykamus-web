//! The life of a correction: written as a draft, reviewed, then published.

use laravel::db;
use laravel::model::{create, update};
use laravel::prelude::*;

use crate::dictionary::Published;
use crate::models::{DictionaryEntry, EntryRevision, RevisionStatus, User};

/// The words of one entry as an admin typed them.
#[laravel::input]
#[validate(authenticated)]
pub struct Correction {
    #[validate(required, max_length(500))]
    arabic: String,
    #[validate(max_length(500))]
    form: Option<String>,
    #[validate(max_length(1000))]
    malay: Option<String>,
    #[validate(max_length(1000))]
    english: Option<String>,
    #[serde(default)]
    hidden: bool,
    #[validate(max_length(500))]
    note: Option<String>,
}

/// Starts a new word under the next free id and returns that id. Visitors see nothing until it is published.
pub async fn add_word(author: &User, correction: Correction) -> laravel::Result<i64> {
    let last: Option<i64> = DictionaryEntry::query().max(DictionaryEntry::id).await?;
    let id = last.unwrap_or(0) + 1;
    create!(DictionaryEntry {
        id: id,
        arabic: "",
        arabic_search: "",
        form: "",
        malay: "",
        english: "",
        hidden: true,
    })
    .await?;
    write(author, id, correction, None).await?;

    Ok(id)
}

/// Saves the draft of an existing entry. An entry has at most one unpublished correction.
pub async fn save_draft(author: &User, entry_id: i64, correction: Correction) -> laravel::Result<()> {
    DictionaryEntry::find(entry_id).await?.or_abort(404)?;
    let open = EntryRevision::query()
        .filter(EntryRevision::entry_id.eq(entry_id) & EntryRevision::status.ne(RevisionStatus::Published))
        .first()
        .await?;

    write(author, entry_id, correction, open).await
}

/// Drops a draft, and the word itself if it was new and never published.
pub async fn discard(revision: EntryRevision) -> laravel::Result<()> {
    let entry_id = revision.entry_id;
    revision.delete().await?;

    let has_history = EntryRevision::query()
        .filter(EntryRevision::entry_id.eq(entry_id))
        .count()
        .await?
        > 0;
    let entry = DictionaryEntry::find(entry_id).await?.or_abort(404)?;
    if !has_history && entry.hidden && entry.arabic.is_empty() {
        entry.delete().await?;
    }

    Ok(())
}

pub async fn review(reviewer: &User, mut revision: EntryRevision) -> laravel::Result<()> {
    update!(revision {
        status: RevisionStatus::Reviewed,
        reviewer_id: Some(reviewer.id),
    })
    .await?;

    Ok(())
}

/// Puts the correction in front of visitors and apps.
pub async fn publish(publisher: &User, mut revision: EntryRevision, published: &Published) -> laravel::Result<()> {
    db::transaction(async |_| {
        let mut entry = DictionaryEntry::find(revision.entry_id).await?.or_abort(404)?;
        keep_original(publisher, &entry).await?;

        update!(entry {
            arabic_search: search_spelling(&entry, &revision.arabic),
            arabic: revision.arabic.clone(),
            form: revision.form.clone(),
            malay: revision.malay.clone(),
            english: revision.english.clone(),
            hidden: revision.hidden,
        })
        .await?;

        let latest: Option<u64> = EntryRevision::query().max(EntryRevision::version).await?;
        update!(revision {
            status: RevisionStatus::Published,
            publisher_id: Some(publisher.id),
            version: Some(latest.unwrap_or(0) + 1),
        })
        .await?;

        Ok(())
    })
    .await?;

    published.refresh().await
}

/// The shipped spelling still finds the word as long as the Arabic itself is unchanged.
fn search_spelling(entry: &DictionaryEntry, arabic: &str) -> String {
    if entry.arabic == arabic {
        entry.arabic_search.clone()
    } else {
        arabic.to_string()
    }
}

/// Before an entry changes for the first time, its history gets a copy of how it was.
async fn keep_original(publisher: &User, entry: &DictionaryEntry) -> laravel::Result<()> {
    let was_published = EntryRevision::query()
        .filter(EntryRevision::entry_id.eq(entry.id) & EntryRevision::status.eq(RevisionStatus::Published))
        .count()
        .await?
        > 0;

    if was_published || entry.arabic.is_empty() {
        return Ok(());
    }

    create!(EntryRevision {
        entry_id: entry.id,
        arabic: &entry.arabic,
        form: &entry.form,
        malay: &entry.malay,
        english: &entry.english,
        hidden: entry.hidden,
        note: Some("Asal".to_string()),
        status: RevisionStatus::Published,
        version: None::<u64>,
        author_id: publisher.id,
        reviewer_id: None::<u64>,
        publisher_id: Some(publisher.id),
    })
    .await?;

    Ok(())
}

/// A correction that can still change. A published one is history.
pub async fn unpublished(id: u64) -> laravel::Result<EntryRevision> {
    let revision = EntryRevision::query()
        .filter(EntryRevision::id.eq(id) & EntryRevision::status.ne(RevisionStatus::Published))
        .first()
        .await?
        .or_abort(404)?;

    Ok(revision)
}

async fn write(
    author: &User,
    entry_id: i64,
    correction: Correction,
    open: Option<EntryRevision>,
) -> laravel::Result<()> {
    let arabic = correction.arabic.trim().to_string();
    let form = correction.form.unwrap_or_default().trim().to_string();
    let malay = correction.malay.unwrap_or_default().trim().to_string();
    let english = correction.english.unwrap_or_default().trim().to_string();

    match open {
        // Changing a reviewed text makes it a draft again: the review was of the old words.
        Some(mut revision) => {
            update!(revision {
                arabic: arabic,
                form: form,
                malay: malay,
                english: english,
                hidden: correction.hidden,
                note: correction.note,
                status: RevisionStatus::Draft,
                author_id: author.id,
                reviewer_id: None::<u64>,
            })
            .await?;
        }
        None => {
            create!(EntryRevision {
                entry_id: entry_id,
                arabic: arabic,
                form: form,
                malay: malay,
                english: english,
                hidden: correction.hidden,
                note: correction.note,
                status: RevisionStatus::Draft,
                version: None::<u64>,
                author_id: author.id,
                reviewer_id: None::<u64>,
                publisher_id: None::<u64>,
            })
            .await?;
        }
    }

    Ok(())
}
