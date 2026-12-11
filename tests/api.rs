use laravel::rate_limit::TooManyAttempts;
use laravel::testing::prelude::*;

#[laravel::test]
async fn searching_returns_a_page_of_entries_and_the_total(app: Application) {
    let body = app
        .get("/api/v1/search?query=kitab&language=ms&limit=5")
        .await
        .assert_ok()
        .json();

    assert_eq!(body["total"], 26);
    assert_eq!(body["results"].as_array().unwrap().len(), 5);
    assert_eq!(body["next_offset"], 5);
    assert!(body["results"][0]["url"].as_str().unwrap().contains("/word/"));
}

#[laravel::test]
async fn the_last_page_has_no_next_offset(app: Application) {
    let body = app
        .get("/api/v1/search?query=kitab&language=ms&offset=25")
        .await
        .assert_ok()
        .json();

    assert!(body["next_offset"].is_null());
}

#[laravel::test]
async fn the_language_is_guessed_from_the_script(app: Application) {
    let body = app.get("/api/v1/search?query=كتاب").await.assert_ok().json();

    assert_eq!(body["language"], "ar");
}

#[laravel::test]
async fn the_limit_is_capped(app: Application) {
    let body = app
        .get("/api/v1/search?query=a&language=en&limit=5000")
        .await
        .assert_ok()
        .json();

    assert_eq!(body["limit"], 100);
}

#[laravel::test]
async fn a_missing_query_is_rejected_with_a_message(app: Application) {
    let body = app.get("/api/v1/search").await.assert_status(422).json();

    assert!(body["message"].as_str().unwrap().contains("query"));
}

#[laravel::test]
async fn an_unknown_language_is_rejected(app: Application) {
    app.get("/api/v1/search?query=kitab&language=fr")
        .await
        .assert_status(422);
}

#[laravel::test]
async fn one_entry_is_fetched_by_id(app: Application) {
    let body = app.get("/api/v1/words/41204").await.assert_ok().json();

    assert_eq!(body["id"], 41204);
    app.get("/api/v1/words/99999999").await.assert_not_found();
}

#[laravel::test]
async fn several_entries_are_fetched_in_one_call(app: Application) {
    let body = app.get("/api/v1/words?ids=1,2,99999999").await.assert_ok().json();

    assert_eq!(body["results"].as_array().unwrap().len(), 2);
    app.get("/api/v1/words").await.assert_status(422);
}

#[laravel::test]
async fn suggestions_start_with_the_typed_text(app: Application) {
    let body = app.get("/api/v1/suggest?query=bu&language=ms").await.assert_ok().json();
    let words = body["suggestions"].as_array().unwrap();

    assert!(!words.is_empty());
    assert!(
        words
            .iter()
            .all(|word| word.as_str().unwrap().to_lowercase().starts_with("bu"))
    );
}

#[laravel::test]
async fn a_word_is_translated_into_another_language(app: Application) {
    let body = app
        .get("/api/v1/translate?query=book&from=en&to=ar")
        .await
        .assert_ok()
        .json();

    assert!(!body["translations"].as_array().unwrap().is_empty());
    assert!(
        body["translations"][0]["text"]
            .as_str()
            .is_some_and(|text| !text.is_empty())
    );
    app.get("/api/v1/translate?query=book&from=en&to=en")
        .await
        .assert_status(422);
    app.get("/api/v1/translate?query=book").await.assert_status(422);
}

#[laravel::test]
async fn spellcheck_flags_a_misspelling_and_suggests_the_fix(app: Application) {
    let wrong = app
        .get("/api/v1/spellcheck?query=maksmum&language=ms")
        .await
        .assert_ok()
        .json();
    let right = app
        .get("/api/v1/spellcheck?query=maksimum&language=ms")
        .await
        .assert_ok()
        .json();

    assert_eq!(wrong["correct"], false);
    assert!(
        wrong["suggestions"]
            .as_array()
            .unwrap()
            .iter()
            .any(|word| word == "Maksimum")
    );
    assert_eq!(right["correct"], true);
}

#[laravel::test]
async fn random_gives_an_uncached_entry(app: Application) {
    app.get("/api/v1/random")
        .await
        .assert_ok()
        .assert_header("cache-control", "no-store");
}

#[laravel::test]
async fn stats_describe_the_dictionary(app: Application) {
    let body = app.get("/api/v1/stats").await.assert_ok().json();

    assert!(body["entries"].as_u64().unwrap() > 70_000);
    assert_eq!(body["languages"].as_array().unwrap().len(), 3);
}

#[laravel::test]
async fn the_openapi_description_covers_every_endpoint(app: Application) {
    let body = app.get("/api/v1/openapi.json").await.assert_ok().json();
    let paths = body["paths"].as_object().unwrap();

    assert_eq!(body["openapi"], "3.1.0");
    for path in [
        "search",
        "words",
        "words/{id}",
        "suggest",
        "translate",
        "spellcheck",
        "random",
        "stats",
    ] {
        assert!(
            paths.contains_key(&format!("/api/v1/{path}")),
            "{path} is not documented"
        );
    }
}

#[laravel::test]
async fn any_website_may_call_the_api_from_a_browser(app: Application) {
    app.get("/api/v1/stats")
        .header("origin", "https://example.org")
        .await
        .assert_header("access-control-allow-origin", "*");
}

#[laravel::test]
async fn clients_that_ask_too_often_are_slowed_down(app: Application) {
    // The allowance refills steadily, so a fast loop must hit the ceiling well before 1,000 calls.
    for _ in 0..1000 {
        let response = app.get("/api/v1/stats").await;

        if response.status() == 429 {
            response.assert_error::<TooManyAttempts>();
            assert!(response.header("retry-after").is_some());
            return;
        }
    }

    panic!("the rate limit never applied");
}
