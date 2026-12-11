//! The OpenAPI 3.1 description of the public API. The developer page and any tool (Postman, code generators) read it from
//! `/api/v1/openapi.json`, so the documentation can never drift from this file.

use serde_json::{Value, json};

fn parameter(name: &str, location: &str, description: &str, required: bool, schema: Value, example: Value) -> Value {
    json!({ "name": name, "in": location, "description": description, "required": required, "schema": schema, "example": example })
}

fn language_parameter(name: &str, description: &str, required: bool, example: &str) -> Value {
    parameter(
        name,
        "query",
        description,
        required,
        json!({ "type": "string", "enum": ["ar", "ms", "en"] }),
        json!(example),
    )
}

fn operation(
    id: &str,
    summary: &str,
    description: &str,
    parameters: Vec<Value>,
    schema: &str,
    example: Value,
) -> Value {
    let mut responses = json!({
        "200": {
            "description": "Success",
            "content": { "application/json": { "schema": { "$ref": format!("#/components/schemas/{schema}") }, "example": example } }
        },
        "429": { "$ref": "#/components/responses/TooManyRequests" }
    });

    if parameters.iter().any(|parameter| parameter["required"] == true) {
        responses["422"] = json!({ "$ref": "#/components/responses/ValidationError" });
    }

    json!({ "operationId": id, "summary": summary, "description": description, "tags": ["Dictionary"], "parameters": parameters, "responses": responses })
}

fn sample_word() -> Value {
    json!({
        "id": 41204,
        "arabic": "سِفْر",
        "form": "كِتَاب",
        "malay": "Buku, Kitab",
        "english": "Book",
        "slug": "41204-buku",
        "url": "https://example.com/word/41204-buku"
    })
}

pub fn spec(base_url: &str) -> Value {
    let word = sample_word();

    json!({
        "openapi": "3.1.0",
        "info": {
            "title": "MyKamus API",
            "version": "1.0.0",
            "summary": "A free Arabic · Malay · English dictionary API.",
            "description": "Search more than 79,000 entries in Arabic, Malay and English. No API key, no sign-up: every endpoint is a read-only `GET` that returns JSON, and any website may call it from the browser (CORS is open). Please keep to the rate limit."
        },
        "servers": [{ "url": base_url, "description": "Production" }],
        "tags": [{ "name": "Dictionary", "description": "Look words up, get suggestions, translate and check spelling." }],
        "paths": {
            "/api/v1/search": { "get": operation(
                "searchWords",
                "Search the dictionary",
                "Finds entries whose Arabic, Malay or English text matches the query, best matches first. Arabic is matched without diacritics (harakat). Results are paged: pass `next_offset` back as `offset` to get the next page.",
                vec![
                    parameter("query", "query", "The word or phrase to look for.", true, json!({ "type": "string" }), json!("kitab")),
                    language_parameter("language", "The language of the query. When left out it is guessed: Arabic script means `ar`, anything else `ms`.", false, "ms"),
                    parameter("limit", "query", "How many results to return (1 to 100).", false, json!({ "type": "integer", "minimum": 1, "maximum": 100, "default": 20 }), json!(5)),
                    parameter("offset", "query", "How many results to skip.", false, json!({ "type": "integer", "minimum": 0, "default": 0 }), json!(0)),
                ],
                "SearchResponse",
                json!({ "query": "kitab", "language": "ms", "total": 26, "limit": 5, "offset": 0, "next_offset": 5, "results": [word] }),
            ) },
            "/api/v1/words/{id}": { "get": {
                "operationId": "getWord",
                "summary": "Get one entry",
                "description": "Returns a single entry by its id.",
                "tags": ["Dictionary"],
                "parameters": [parameter("id", "path", "The entry id.", true, json!({ "type": "integer" }), json!(41204))],
                "responses": {
                    "200": { "description": "Success", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Word" }, "example": word } } },
                    "404": { "$ref": "#/components/responses/NotFound" },
                    "429": { "$ref": "#/components/responses/TooManyRequests" }
                }
            } },
            "/api/v1/words": { "get": operation(
                "getWords",
                "Get several entries",
                "Returns up to 100 entries by id in one request. Ids that do not exist are left out.",
                vec![parameter("ids", "query", "Comma-separated entry ids.", true, json!({ "type": "string" }), json!("41204,35220"))],
                "WordsResponse",
                json!({ "results": [word] }),
            ) },
            "/api/v1/suggest": { "get": operation(
                "suggestWords",
                "Autocomplete suggestions",
                "Words that start like the text typed so far. Meant to be called as the user types (at least two characters).",
                vec![
                    parameter("query", "query", "The text typed so far.", true, json!({ "type": "string" }), json!("mak")),
                    language_parameter("language", "The language of the text. Guessed from the script when left out.", false, "ms"),
                    parameter("limit", "query", "How many suggestions to return (1 to 20).", false, json!({ "type": "integer", "minimum": 1, "maximum": 20, "default": 8 }), json!(5)),
                ],
                "SuggestResponse",
                json!({ "query": "mak", "language": "ms", "suggestions": ["Makan", "Makmal", "Makanan", "Makhluk", "Maksimum"] }),
            ) },
            "/api/v1/translate": { "get": operation(
                "translate",
                "Translate a word",
                "Looks the word up in one language and returns what it is called in another, with the full entry for each answer.",
                vec![
                    parameter("query", "query", "The word to translate.", true, json!({ "type": "string" }), json!("book")),
                    language_parameter("from", "The language of the word. Guessed from the script when left out.", false, "en"),
                    language_parameter("to", "The language to translate into.", true, "ar"),
                ],
                "TranslateResponse",
                json!({ "query": "book", "from": "en", "to": "ar", "translations": [{ "text": "سِفْر", "entry": word }] }),
            ) },
            "/api/v1/spellcheck": { "get": operation(
                "spellcheck",
                "Check a spelling",
                "Tells whether the word is in the dictionary and, when it is not, offers words that are spelled almost the same. Works for Malay and English.",
                vec![
                    parameter("query", "query", "The word to check.", true, json!({ "type": "string" }), json!("maksmum")),
                    language_parameter("language", "The language of the word. Guessed from the script when left out.", false, "ms"),
                ],
                "SpellcheckResponse",
                json!({ "query": "maksmum", "language": "ms", "correct": false, "suggestions": ["Maksimum", "Maksud", "Makmur"] }),
            ) },
            "/api/v1/random": { "get": operation(
                "randomWord",
                "A random entry",
                "A different entry on every call (never cached). Handy for a \"word of the day\" or a quiz.",
                vec![],
                "Word",
                word.clone(),
            ) },
            "/api/v1/stats": { "get": operation(
                "stats",
                "Dictionary facts",
                "How many entries there are, which languages, and the API version.",
                vec![],
                "Stats",
                json!({ "entries": 79000, "languages": [{ "code": "ar", "name": "Arabic" }, { "code": "ms", "name": "Malay" }, { "code": "en", "name": "English" }], "api_version": "1" }),
            ) }
        },
        "components": {
            "schemas": {
                "Word": {
                    "type": "object",
                    "description": "One dictionary entry. Malay and English can hold several meanings, separated by commas.",
                    "required": ["id", "arabic", "form", "malay", "english", "slug", "url"],
                    "properties": {
                        "id": { "type": "integer", "description": "Stable entry id." },
                        "arabic": { "type": "string", "description": "The Arabic word, with diacritics." },
                        "form": { "type": "string", "description": "The Arabic explanation or related form (can be empty)." },
                        "malay": { "type": "string", "description": "The Malay meaning(s)." },
                        "english": { "type": "string", "description": "The English meaning(s)." },
                        "slug": { "type": "string", "description": "URL-friendly name of the entry." },
                        "url": { "type": "string", "description": "The entry's page on the website." }
                    }
                },
                "SearchResponse": {
                    "type": "object",
                    "required": ["query", "language", "total", "limit", "offset", "next_offset", "results"],
                    "properties": {
                        "query": { "type": "string" },
                        "language": { "type": "string", "enum": ["ar", "ms", "en"] },
                        "total": { "type": "integer", "description": "How many entries match in all." },
                        "limit": { "type": "integer" },
                        "offset": { "type": "integer" },
                        "next_offset": { "type": ["integer", "null"], "description": "Pass as `offset` for the next page; null on the last page." },
                        "results": { "type": "array", "items": { "$ref": "#/components/schemas/Word" } }
                    }
                },
                "WordsResponse": { "type": "object", "required": ["results"], "properties": { "results": { "type": "array", "items": { "$ref": "#/components/schemas/Word" } } } },
                "SuggestResponse": {
                    "type": "object",
                    "required": ["query", "language", "suggestions"],
                    "properties": { "query": { "type": "string" }, "language": { "type": "string" }, "suggestions": { "type": "array", "items": { "type": "string" } } }
                },
                "TranslateResponse": {
                    "type": "object",
                    "required": ["query", "from", "to", "translations"],
                    "properties": {
                        "query": { "type": "string" },
                        "from": { "type": "string" },
                        "to": { "type": "string" },
                        "translations": {
                            "type": "array",
                            "items": { "type": "object", "required": ["text", "entry"], "properties": { "text": { "type": "string" }, "entry": { "$ref": "#/components/schemas/Word" } } }
                        }
                    }
                },
                "SpellcheckResponse": {
                    "type": "object",
                    "required": ["query", "language", "correct", "suggestions"],
                    "properties": {
                        "query": { "type": "string" },
                        "language": { "type": "string" },
                        "correct": { "type": "boolean", "description": "True when the dictionary knows the word." },
                        "suggestions": { "type": "array", "items": { "type": "string" } }
                    }
                },
                "Stats": {
                    "type": "object",
                    "required": ["entries", "languages", "api_version"],
                    "properties": {
                        "entries": { "type": "integer" },
                        "languages": { "type": "array", "items": { "type": "object", "properties": { "code": { "type": "string" }, "name": { "type": "string" } } } },
                        "api_version": { "type": "string" }
                    }
                },
                "Error": { "type": "object", "required": ["message"], "properties": { "message": { "type": "string" } } }
            },
            "responses": {
                "ValidationError": {
                    "description": "A parameter is missing or not valid.",
                    "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Error" }, "example": { "message": "The `query` parameter is required." } } }
                },
                "NotFound": {
                    "description": "There is no such entry.",
                    "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Error" }, "example": { "message": "Not Found" } } }
                },
                "TooManyRequests": {
                    "description": "The rate limit was reached. Wait the number of seconds in the `Retry-After` header.",
                    "headers": { "Retry-After": { "description": "Seconds to wait.", "schema": { "type": "integer" } } },
                    "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Error" }, "example": { "message": "Too Many Attempts." } } }
                }
            }
        }
    })
}
