use laravel::testing::prelude::*;

#[laravel::test]
async fn suggestions_start_with_the_typed_text(app: Application) {
    let body = app.get("/api/suggest?query=bu&language=ms").await.assert_ok().json();
    let words = body.as_array().unwrap();

    assert!(!words.is_empty());
    assert!(
        words
            .iter()
            .all(|word| word.as_str().unwrap().to_lowercase().starts_with("bu"))
    );
}

#[laravel::test]
async fn entries_are_returned_by_id(app: Application) {
    let body = app.get("/api/entries?ids=1,2").await.assert_ok().json();

    assert_eq!(body.as_array().unwrap().len(), 2);
}

#[laravel::test]
async fn more_results_continue_after_the_given_offset(app: Application) {
    let body = app
        .get("/api/search?query=a&language=en&offset=30")
        .await
        .assert_ok()
        .json();

    assert_eq!(body["results"].as_array().unwrap().len(), 30);
    assert_eq!(body["next_offset"], 60);
}
