-- Entries spelt alike may mean different things (صَرْف: "pemecatan", "morfologi", "peredaran zaman"). A phrase is built
-- on one of them, so a link says what it stands on:
--   meaning:  the word's meaning shares a word with the phrase's (عِلْمُ الصَّرْف, "morfologi");
--   only:     the only entry spelt so;
--   spelling: one of several spelt so, and the meanings did not tell which (صَرْف أَجْنَبِيّ, "penukaran valuta asing",
--             a sense no صَرْف entry gives). Kept for a person to choose, and not shown to visitors.
ALTER TABLE lexicon.phrase_words
    ADD COLUMN basis text NOT NULL DEFAULT 'spelling' CHECK (basis IN ('meaning', 'only', 'spelling'));
