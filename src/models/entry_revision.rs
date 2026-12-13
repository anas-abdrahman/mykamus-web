use laravel::model::model;
use laravel::prelude::*;
use laravel::time::Timestamp;
use serde::{Deserialize, Serialize};

/// Where a correction is on its way to visitors. Only published ones reach them.
#[derive(Clone, Copy, Debug, PartialEq, Serialize, Deserialize, Enum)]
#[serde(rename_all = "snake_case")]
pub enum RevisionStatus {
    Draft,
    Reviewed,
    Published,
}

#[model]
pub struct EntryRevision {
    pub id: u64,
    pub entry_id: i64,
    pub arabic: String,
    pub form: String,
    pub malay: String,
    pub english: String,
    pub hidden: bool,
    pub note: Option<String>,
    pub status: RevisionStatus,
    pub version: Option<u64>,
    pub author_id: u64,
    pub reviewer_id: Option<u64>,
    pub publisher_id: Option<u64>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}
