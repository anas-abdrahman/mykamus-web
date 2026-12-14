-- A dictionary entry is a word (سَلَام، كَتَبَ - يَكْتُبُ) or a phrase built on words (أَلْقَى تَحِيَّةً أو سَلَاماً). A phrase
-- stays an entry of its own, with its id, meanings and links; it is linked to the words it is built on, so a word can
-- show its phrases as examples. The rules of package phrases fill both; a person may correct them, and the rules then
-- leave what a person decided alone.
ALTER TABLE lexicon.entries
    ADD COLUMN entry_kind text NOT NULL DEFAULT 'word' CHECK (entry_kind IN ('word', 'phrase')),
    ADD COLUMN entry_kind_origin text NOT NULL DEFAULT 'rule' CHECK (entry_kind_origin IN ('rule', 'person'));

CREATE TABLE lexicon.phrase_words (
    phrase_entry_id bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    word_entry_id   bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    -- Where the word is in the phrase, counting its Arabic words from 0.
    position        smallint NOT NULL DEFAULT 0 CHECK (position >= 0),
    origin          text NOT NULL DEFAULT 'rule' CHECK (origin IN ('rule', 'person')),
    review_status   text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (phrase_entry_id, word_entry_id),
    CHECK (phrase_entry_id <> word_entry_id)
);
CREATE INDEX phrase_words_word ON lexicon.phrase_words (word_entry_id);
