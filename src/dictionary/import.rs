//! Reads the shipped SQLite dictionary into the `entries` table.

use std::path::PathBuf;

use laravel::model::row;
use rusqlite::{Connection, OpenFlags};

use crate::models::DictionaryEntry;

const ROWS_PER_INSERT: usize = 500;

pub async fn run() -> laravel::Result<()> {
    let entries = read()?;

    for chunk in entries.chunks(ROWS_PER_INSERT) {
        let rows = chunk.iter().map(|entry| {
            row!(DictionaryEntry {
                id: entry.id,
                arabic: &entry.arabic,
                arabic_search: &entry.arabic_search,
                form: &entry.form,
                malay: &entry.malay,
                english: &entry.english,
                hidden: false,
            })
        });
        DictionaryEntry::insert(rows).await?;
    }

    Ok(())
}

struct Shipped {
    id: i64,
    arabic: String,
    arabic_search: String,
    form: String,
    malay: String,
    english: String,
}

fn read() -> rusqlite::Result<Vec<Shipped>> {
    let path = std::env::var("DICTIONARY_PATH").unwrap_or_else(|_| "resources/data/kamus.db".into());
    let connection = Connection::open_with_flags(PathBuf::from(path), OpenFlags::SQLITE_OPEN_READ_ONLY)?;
    let mut statement =
        connection.prepare("SELECT id, arab_cari, arab_ori, arab_des, melayu, english FROM kamus ORDER BY id")?;

    statement
        .query_map([], |row| {
            let text = |column| -> rusqlite::Result<String> {
                Ok(row
                    .get::<_, Option<String>>(column)?
                    .unwrap_or_default()
                    .trim()
                    .to_string())
            };
            let arabic_search = text(1)?;
            let original = text(2)?;

            Ok(Shipped {
                id: row.get(0)?,
                arabic: if original.is_empty() {
                    arabic_search.clone()
                } else {
                    original
                },
                arabic_search,
                form: text(3)?,
                malay: text(4)?,
                english: text(5)?,
            })
        })?
        .collect()
}
