pub mod import;

use std::sync::{Arc, RwLock};

use serde::Serialize;

use crate::models::DictionaryEntry;

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum Language {
    Arabic,
    Malay,
    English,
}

impl Language {
    pub fn parse(code: &str) -> Option<Self> {
        match code {
            "ar" => Some(Self::Arabic),
            "ms" => Some(Self::Malay),
            "en" => Some(Self::English),
            _ => None,
        }
    }

    pub fn code(self) -> &'static str {
        match self {
            Self::Arabic => "ar",
            Self::Malay => "ms",
            Self::English => "en",
        }
    }
}

#[derive(Serialize, Clone)]
pub struct Entry {
    pub id: u32,
    pub arabic: String,
    pub form: String,
    pub malay: String,
    pub english: String,
    pub slug: String,
    #[serde(skip)]
    search_ar: String,
    #[serde(skip)]
    search_ms: String,
    #[serde(skip)]
    search_en: String,
}

impl Entry {
    fn new(row: &DictionaryEntry) -> Option<Self> {
        let id = u32::try_from(row.id).ok()?;

        Some(Self {
            id,
            slug: slug(id, &row.malay, &row.english),
            search_ar: format!(
                "{} {}",
                normalize_arabic(&row.arabic_search),
                normalize_arabic(&row.arabic)
            ),
            search_ms: normalize_latin(&row.malay),
            search_en: normalize_latin(&row.english),
            arabic: row.arabic.clone(),
            form: row.form.clone(),
            malay: row.malay.clone(),
            english: row.english.clone(),
        })
    }
}

pub struct Dictionary {
    entries: Vec<Entry>,
}

/// The dictionary visitors see, held in memory for fast ranked search and reloaded after a publication.
pub struct Published(RwLock<Arc<Dictionary>>);

impl Published {
    pub async fn load() -> laravel::Result<Self> {
        Ok(Self(RwLock::new(Arc::new(Dictionary::load().await?))))
    }

    pub fn current(&self) -> Arc<Dictionary> {
        self.0.read().unwrap_or_else(std::sync::PoisonError::into_inner).clone()
    }

    pub async fn refresh(&self) -> laravel::Result<()> {
        let loaded = Arc::new(Dictionary::load().await?);
        *self.0.write().unwrap_or_else(std::sync::PoisonError::into_inner) = loaded;

        Ok(())
    }
}

pub async fn get() -> laravel::Result<Arc<Dictionary>> {
    Ok(laravel::resolve::<Published>().await?.current())
}

impl Dictionary {
    async fn load() -> laravel::Result<Self> {
        let entries = DictionaryEntry::query()
            .filter(DictionaryEntry::hidden.eq(false))
            .order_by(DictionaryEntry::id.asc())
            .get()
            .await?
            .into_iter()
            .filter_map(|row| Entry::new(&row))
            .collect();

        Ok(Self { entries })
    }

    pub fn len(&self) -> usize {
        self.entries.len()
    }

    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }

    pub fn find(&self, id: u32) -> Option<&Entry> {
        self.entries
            .binary_search_by_key(&id, |entry| entry.id)
            .ok()
            .map(|index| &self.entries[index])
    }

    /// Any entry; the same seed always gives the same one.
    pub fn random(&self, seed: u64) -> &Entry {
        &self.entries[(seed % self.entries.len() as u64) as usize]
    }

    pub fn find_many(&self, ids: &[u32]) -> Vec<&Entry> {
        ids.iter().filter_map(|id| self.find(*id)).collect()
    }

    /// One page of results, best matches first, and the total number of matches.
    pub fn search(&self, query: &str, language: Language, offset: usize, limit: usize) -> (Vec<&Entry>, usize) {
        let ranked = self.rank(query, language, usize::MAX);
        let total = ranked.len();

        (ranked.into_iter().skip(offset).take(limit).collect(), total)
    }

    /// Words spelled almost like the text, for "did you mean". Only Malay and English have Latin spelling to compare.
    pub fn did_you_mean(&self, query: &str, language: Language, limit: usize) -> Vec<String> {
        if language == Language::Arabic {
            return Vec::new();
        }

        let needle = normalize_latin(query);
        let length = needle.chars().count();
        let allowed = match length {
            0..=2 => return Vec::new(),
            3..=4 => 1,
            5..=8 => 2,
            _ => 3,
        };

        let mut best: Vec<(usize, String)> = Vec::new();
        let mut seen = std::collections::HashSet::new();

        for entry in &self.entries {
            let text = if language == Language::Malay {
                &entry.malay
            } else {
                &entry.english
            };

            for part in text.split([',', ';']) {
                let word = part.trim();
                let folded = normalize_latin(word);

                if folded.chars().count().abs_diff(length) > allowed || folded == needle || !seen.insert(folded.clone())
                {
                    continue;
                }

                if let Some(distance) = edit_distance(&needle, &folded, allowed) {
                    best.push((distance, word.to_string()));
                }
            }
        }

        best.sort_by_key(|(distance, word)| (*distance, word.len()));
        best.into_iter().take(limit).map(|(_, word)| word).collect()
    }

    /// Distinct headwords starting with the text, for the autocomplete list.
    pub fn suggest(&self, query: &str, language: Language, limit: usize) -> Vec<String> {
        let mut seen = std::collections::HashSet::new();
        let mut words = Vec::new();

        for entry in self.rank(query, language, limit * 6) {
            let word = match language {
                Language::Arabic => entry.arabic.clone(),
                Language::Malay => first_meaning(&entry.malay),
                Language::English => first_meaning(&entry.english),
            };

            if !word.is_empty() && seen.insert(word.to_lowercase()) {
                words.push(word);
            }

            if words.len() == limit {
                break;
            }
        }

        words
    }

    fn rank(&self, query: &str, language: Language, keep: usize) -> Vec<&Entry> {
        let needle = match language {
            Language::Arabic => strip_article(&normalize_arabic(query)),
            _ => normalize_latin(query),
        };

        if needle.chars().count() < 1 {
            return Vec::new();
        }

        let mut hits: Vec<(u8, usize, u32, &Entry)> = Vec::new();

        for entry in &self.entries {
            let haystack = match language {
                Language::Arabic => &entry.search_ar,
                Language::Malay => &entry.search_ms,
                Language::English => &entry.search_en,
            };

            if let Some(tier) = tier(haystack, &needle, language) {
                hits.push((tier, haystack.len(), entry.id, entry));
            }
        }

        hits.sort_unstable_by_key(|(tier, length, id, _)| (*tier, *length, *id));
        hits.truncate(keep);

        hits.into_iter().map(|(_, _, _, entry)| entry).collect()
    }
}

/// 0 exact, 1 a whole meaning equals it, 2 starts with it, 3 a word starts with it, 4 contains it.
fn tier(haystack: &str, needle: &str, language: Language) -> Option<u8> {
    if !haystack.contains(needle) {
        return None;
    }

    if language == Language::Arabic {
        let mut parts = haystack.split(' ');
        if parts.any(|part| part == needle) {
            return Some(0);
        }
        if haystack.split(' ').any(|part| part.starts_with(needle)) {
            return Some(2);
        }
        return Some(4);
    }

    if haystack == needle {
        return Some(0);
    }

    if haystack.split([',', ';']).any(|part| part.trim() == needle) {
        return Some(1);
    }

    if haystack.starts_with(needle) {
        return Some(2);
    }

    if haystack
        .split([' ', ',', ';', '(', ')', '/', '-'])
        .any(|word| word.starts_with(needle))
    {
        return Some(3);
    }

    Some(4)
}

/// Levenshtein distance, or `None` once it is certain to exceed `max_distance`.
fn edit_distance(from: &str, to: &str, max_distance: usize) -> Option<usize> {
    let from: Vec<char> = from.chars().collect();
    let to: Vec<char> = to.chars().collect();
    let mut previous: Vec<usize> = (0..=to.len()).collect();

    for (row, from_char) in from.iter().enumerate() {
        let mut current = vec![row + 1];

        for (column, to_char) in to.iter().enumerate() {
            let cost = usize::from(from_char != to_char);
            current.push(
                (previous[column] + cost)
                    .min(previous[column + 1] + 1)
                    .min(current[column] + 1),
            );
        }

        if current.iter().all(|distance| *distance > max_distance) {
            return None;
        }

        previous = current;
    }

    let distance = previous[to.len()];

    (distance <= max_distance).then_some(distance)
}

fn first_meaning(text: &str) -> String {
    text.split([',', ';']).next().unwrap_or("").trim().to_string()
}

pub fn normalize_latin(text: &str) -> String {
    text.chars()
        .filter(|c| !matches!(c, '\'' | '`' | '\u{2019}' | '\u{2018}' | '\u{00B4}'))
        .flat_map(char::to_lowercase)
        .collect::<String>()
        .split_whitespace()
        .collect::<Vec<_>>()
        .join(" ")
}

pub fn normalize_arabic(text: &str) -> String {
    let folded: String = text
        .chars()
        .filter_map(|c| match c {
            '\u{064B}'..='\u{065F}' | '\u{0670}' | '\u{0640}' | '\u{06D6}'..='\u{06ED}' => None,
            '\u{0623}' | '\u{0625}' | '\u{0622}' | '\u{0671}' => Some('\u{0627}'),
            '\u{0649}' => Some('\u{064A}'),
            '\u{0629}' => Some('\u{0647}'),
            '\u{0624}' => Some('\u{0648}'),
            '\u{0626}' => Some('\u{064A}'),
            other => Some(other),
        })
        .collect();

    folded.split_whitespace().collect::<Vec<_>>().join(" ")
}

fn strip_article(text: &str) -> String {
    let stripped = text.strip_prefix("\u{0627}\u{0644}").unwrap_or(text);

    if stripped.is_empty() {
        text.to_string()
    } else {
        stripped.to_string()
    }
}

pub fn is_arabic(text: &str) -> bool {
    text.chars().any(|c| ('\u{0600}'..='\u{06FF}').contains(&c))
}

fn slug(id: u32, malay: &str, english: &str) -> String {
    let source = if malay.trim().is_empty() { english } else { malay };
    let words: String = first_meaning(source)
        .to_lowercase()
        .chars()
        .map(|c| if c.is_ascii_alphanumeric() { c } else { '-' })
        .collect();
    let words = words
        .split('-')
        .filter(|part| !part.is_empty())
        .collect::<Vec<_>>()
        .join("-");
    let words: String = words.chars().take(60).collect();

    if words.is_empty() {
        id.to_string()
    } else {
        format!("{id}-{words}")
    }
}

impl Dictionary {
    pub fn slugs(&self, start: usize, count: usize) -> impl Iterator<Item = &str> {
        self.entries
            .iter()
            .skip(start)
            .take(count)
            .map(|entry| entry.slug.as_str())
    }
}
