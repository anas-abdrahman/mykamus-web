use laravel::testing::prelude::*;

#[laravel::test]
async fn the_home_page_renders(app: Application) {
    app.get("/").await.assert_ok();
}

#[laravel::test]
async fn searching_lists_matching_entries(app: Application) {
    app.get("/?q=book&l=en").await.assert_ok().assert_see("class=\"card entry\"").assert_see("results for");
}

#[laravel::test]
async fn arabic_text_is_searched_as_arabic(app: Application) {
    app.get("/?q=كتاب").await.assert_ok().assert_see("card entry");
}

#[laravel::test]
async fn a_word_page_renders(app: Application) {
    app.get("/word/1").await.assert_ok().assert_see("class=\"detail\"");
}

#[laravel::test]
async fn unknown_words_and_pages_are_not_found(app: Application) {
    app.get("/word/99999999").await.assert_not_found();
    app.get("/nope").await.assert_not_found().assert_see("404");
}

#[laravel::test]
async fn the_sitemap_lists_word_pages(app: Application) {
    app.get("/sitemap.xml").await.assert_ok().assert_see("/sitemap/1");
    app.get("/sitemap/1").await.assert_ok().assert_see("/word/1-");
}

#[laravel::test]
async fn pages_set_no_cookies(app: Application) {
    let response = app.get("/").await;
    let cookie = response.header("set-cookie");

    response.assert_ok();
    assert!(cookie.is_none());
}

#[laravel::test]
async fn the_chosen_language_tab_is_kept(app: Application) {
    app.get("/?q=maksimum&l=ar").await.assert_ok().assert_see("value=\"ar\" checked");
    app.get("/?q=maksimum&l=ms").await.assert_ok().assert_see("value=\"ms\" checked");
}

#[laravel::test]
async fn an_empty_result_offers_the_languages_that_do_match(app: Application) {
    app.get("/?q=maksimum&l=ar").await.assert_ok().assert_see("No result found").assert_see("l=ms");
}

#[laravel::test]
async fn a_misspelled_word_gets_suggestions(app: Application) {
    app.get("/?q=maksmum&l=ms").await.assert_ok().assert_see("Did you mean").assert_see("Maksimum");
}
