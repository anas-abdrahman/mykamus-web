use laravel::testing::prelude::*;

#[laravel::test]
async fn suggestions_start_with_the_typed_text(app: Application) {
    let body = app.get("/api/suggest?q=bu&l=ms").await.assert_ok().json();
    let words = body.as_array().unwrap();

    assert!(!words.is_empty());
    assert!(words.iter().all(|word| word.as_str().unwrap().to_lowercase().starts_with("bu")));
}

#[laravel::test]
async fn entries_are_returned_by_id(app: Application) {
    let body = app.get("/api/entries?ids=1,2").await.assert_ok().json();

    assert_eq!(body.as_array().unwrap().len(), 2);
}
