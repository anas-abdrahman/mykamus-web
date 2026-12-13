use laravel::model::model;
use laravel::time::Timestamp;

/// One word of the dictionary as it stands now.
#[model(table = "entries")]
pub struct DictionaryEntry {
    pub id: i64,
    pub arabic: String,
    #[serde(skip)]
    pub arabic_search: String,
    pub form: String,
    pub malay: String,
    pub english: String,
    pub hidden: bool,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}
