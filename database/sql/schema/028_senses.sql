-- The first dictionary wrote each sense of a word as an entry of its own (بَأْس: keberanian, kekuatan, siksaan…). They
-- are put together as one word with numbered senses, and no entry is deleted: each keeps its id, meanings, history and
-- links, so a favourite on a phone or a phrase built on one sense still points at it.
--   main_entry_id:  the main entry of the word, the same for all its senses (the main entry points at itself); empty
--                   for a word written as one entry.
--   sense_position: the sense's number in the word, from 1.
--   duplicate_of:   a copy (the same headword and the same meanings) is hidden and points at the entry kept.
--   grouping_origin: 'rule' when package senses made it, 'person' when a person decided; the rules leave a person's
--                   decision alone.
ALTER TABLE lexicon.entries
    ADD COLUMN main_entry_id   bigint REFERENCES lexicon.entries (id) ON DELETE SET NULL,
    ADD COLUMN sense_position  smallint CHECK (sense_position >= 1),
    ADD COLUMN duplicate_of    bigint REFERENCES lexicon.entries (id) ON DELETE SET NULL,
    ADD COLUMN grouping_origin text NOT NULL DEFAULT 'rule' CHECK (grouping_origin IN ('rule', 'person'));
CREATE INDEX entries_main_entry ON lexicon.entries (main_entry_id) WHERE main_entry_id IS NOT NULL;
