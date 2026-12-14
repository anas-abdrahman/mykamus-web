-- Gender and number are not synonyms: they get relations of their own.
INSERT INTO language.relation_types (code, name, is_symmetric) VALUES
    ('feminine_of', 'Feminine of', false), ('plural_of', 'Plural of', false)
ON CONFLICT DO NOTHING;
