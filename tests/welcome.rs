use laravel::testing::prelude::*;

#[laravel::test]
async fn the_home_page_renders_without_results(app: Application) {
    app.get("/")
        .await
        .assert_inertia()
        .component("Home")
        .equals("query", "")
        .equals("language", "ar")
        .equals("result_count", 0);
}

#[laravel::test]
async fn searching_lists_matching_entries_and_counts_them(app: Application) {
    app.get("/?query=kitab&language=ms")
        .await
        .assert_inertia()
        .component("Home")
        .equals("result_count", 26)
        .has_count("results", 26)
        .missing("alternatives.0");
}

#[laravel::test]
async fn arabic_text_is_searched_as_arabic(app: Application) {
    app.get("/?query=كتاب")
        .await
        .assert_inertia()
        .equals("language", "ar")
        .has("results.0");
}

#[laravel::test]
async fn a_long_result_list_offers_the_next_page(app: Application) {
    app.get("/?query=a&language=en")
        .await
        .assert_inertia()
        .has_count("results", 30)
        .equals("next_offset", 30);
}

#[laravel::test]
async fn the_chosen_language_tab_is_kept(app: Application) {
    app.get("/?query=maksimum&language=ar")
        .await
        .assert_inertia()
        .equals("language", "ar");
    app.get("/?query=maksimum&language=ms")
        .await
        .assert_inertia()
        .equals("language", "ms");
}

#[laravel::test]
async fn an_empty_result_offers_the_languages_that_do_match(app: Application) {
    app.get("/?query=maksimum&language=ar")
        .await
        .assert_inertia()
        .equals("result_count", 0)
        .equals("alternatives.0.code", "ms")
        .equals("alternatives.0.count", 13);
}

#[laravel::test]
async fn a_misspelled_word_gets_suggestions(app: Application) {
    app.get("/?query=maksmum&language=ms")
        .await
        .assert_inertia()
        .contains("suggestions", "Maksimum");
}

#[laravel::test]
async fn a_word_page_shows_the_entry(app: Application) {
    app.get("/word/1")
        .await
        .assert_inertia()
        .component("Word")
        .equals("entry.id", 1)
        .has("entry.arabic");
}

#[laravel::test]
async fn unknown_words_are_not_found(app: Application) {
    app.get("/word/99999999").await.assert_not_found();
    app.get("/nope").await.assert_not_found();
}

#[laravel::test]
async fn favorites_open_on_the_requested_tab(app: Application) {
    app.get("/favorites?tab=history")
        .await
        .assert_inertia()
        .component("Favorites")
        .equals("tab", "history");
    app.get("/favorites").await.assert_inertia().equals("tab", "favorites");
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
async fn the_developer_page_is_public(app: Application) {
    app.get("/developers")
        .await
        .assert_inertia()
        .component("Developers")
        .has("base_url");
}

#[laravel::test]
async fn random_goes_to_a_word_page(app: Application) {
    app.get("/random").await.assert_redirect();
}

#[laravel::test]
async fn a_word_has_its_own_share_picture(app: Application) {
    let response = app.get("/og/41204-buku").await;
    response.assert_ok();
    assert_eq!(response.header("content-type"), Some("image/png"));
    assert!(
        response
            .header("cache-control")
            .is_some_and(|value| value.contains("max-age"))
    );

    app.get("/og").await.assert_ok();
    app.get("/og/99999999-nope").await.assert_status(404);
}

#[laravel::test]
async fn a_word_page_points_to_its_share_picture(app: Application) {
    app.get("/word/41204-buku")
        .await
        .assert_ok()
        .assert_see("/og/41204-buku")
        .assert_see("summary_large_image");
}

#[laravel::test]
async fn the_site_can_be_installed_as_an_app(app: Application) {
    app.get("/").await.assert_ok().assert_see("/manifest.json");
    app.get("/manifest.json").await.assert_ok().assert_see("standalone");
    app.get("/sw.js").await.assert_ok();
    app.get("/offline.html").await.assert_ok();
}

#[laravel::test]
async fn pages_describe_themselves_to_search_engines(app: Application) {
    app.get("/word/41204-buku")
        .await
        .assert_ok()
        .assert_see("application/ld+json")
        .assert_see("DefinedTerm");

    app.get("/")
        .await
        .assert_ok()
        .assert_see("SearchAction")
        .assert_see("search_term_string");
}

#[laravel::test]
async fn the_ad_seller_file_is_served(app: Application) {
    app.get("/app-ads.txt")
        .await
        .assert_ok()
        .assert_see("google.com, pub-4843117985594278, DIRECT");
}

#[laravel::test]
async fn the_visitor_counter_stays_quiet_until_it_is_set_up(app: Application) {
    app.get("/analytics.js")
        .await
        .assert_ok()
        .assert_see("no visitor counter");
}

#[laravel::test]
async fn the_privacy_policy_has_its_own_page(app: Application) {
    app.get("/privacy").await.assert_ok().assert_see("Privacy Policy");
}

#[laravel::test]
async fn a_missing_file_is_never_cached(app: Application) {
    app.get("/build/assets/gone-12345.js")
        .await
        .assert_status(404)
        .assert_header("cache-control", "no-store");
}
