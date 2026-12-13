use app::models::{EntryRevision, RevisionStatus, Role, User};
use laravel::model::create;
use laravel::testing::prelude::*;

async fn person(role: Role) -> laravel::Result<User> {
    let name = format!("{role:?}").to_lowercase();
    let user = create!(User {
        name: &name,
        email: format!("{name}@example.com"),
        password: "password-for-tests",
        role: role,
    })
    .await?;

    Ok(user)
}

fn correction(malay: &str) -> [(&'static str, String); 3] {
    [
        ("arabic", "كِتَاب".to_string()),
        ("malay", malay.to_string()),
        ("english", "Test word".to_string()),
    ]
}

async fn only_revision() -> laravel::Result<EntryRevision> {
    Ok(EntryRevision::query().first().await?.expect("a revision"))
}

#[laravel::test]
async fn guests_are_sent_to_the_login_page(app: Application) {
    app.get("/admin").await.assert_redirect_to("/admin/login");
    app.post("/admin/entries/1/revision")
        .form(correction("x"))
        .await
        .assert_redirect_to("/admin/login");
}

#[laravel::test]
async fn a_wrong_password_does_not_log_in(app: Application) -> laravel::Result<()> {
    person(Role::Admin).await?;

    app.post("/admin/login")
        .form([("email", "admin@example.com"), ("password", "wrong")])
        .await
        .assert_guest();
    app.post("/admin/login")
        .form([("email", "admin@example.com"), ("password", "password-for-tests")])
        .await
        .assert_redirect_to("/admin");

    Ok(())
}

#[laravel::test]
async fn a_draft_reaches_nobody_until_it_is_published(app: Application) -> laravel::Result<()> {
    let admin = person(Role::Admin).await?;
    let before = app.get("/api/v1/words/1").await.assert_ok().json();

    app.post("/admin/entries/1/revision")
        .acting_as(&admin)
        .form(correction("Perkataan ujian"))
        .await
        .assert_redirect();
    assert_eq!(app.get("/api/v1/words/1").await.json()["malay"], before["malay"]);
    assert_eq!(app.get("/api/v1/changes").await.json()["results"], json!([]));

    let revision = only_revision().await?;
    app.post(format!("/admin/revisions/{}/publish", revision.id))
        .acting_as(&admin)
        .await
        .assert_redirect();

    assert_eq!(app.get("/api/v1/words/1").await.json()["malay"], "Perkataan ujian");
    let changes = app.get("/api/v1/changes").await.json();
    assert_eq!(changes["version"], 1);
    assert_eq!(changes["results"][0]["id"], 1);
    assert_eq!(changes["results"][0]["reviewed"], false);
    assert_eq!(app.get("/api/v1/changes?after=1").await.json()["results"], json!([]));

    Ok(())
}

#[laravel::test]
async fn a_hidden_entry_disappears_from_the_dictionary(app: Application) -> laravel::Result<()> {
    let admin = person(Role::Admin).await?;
    let mut fields = correction("").to_vec();
    fields.push(("hidden", "1".to_string()));

    app.post("/admin/entries/2/revision")
        .acting_as(&admin)
        .form(fields)
        .await
        .assert_redirect();
    let revision = only_revision().await?;
    app.post(format!("/admin/revisions/{}/publish", revision.id))
        .acting_as(&admin)
        .await;

    app.get("/api/v1/words/2").await.assert_status(404);

    Ok(())
}

#[laravel::test]
async fn only_an_admin_writes_and_publishes(app: Application) -> laravel::Result<()> {
    let admin = person(Role::Admin).await?;
    let teacher = person(Role::Teacher).await?;

    app.post("/admin/entries/1/revision")
        .acting_as(&teacher)
        .form(correction("Satu"))
        .await
        .assert_status(403);
    app.post("/admin/entries")
        .acting_as(&teacher)
        .form(correction("Satu"))
        .await
        .assert_status(403);
    app.post("/admin/entries/1/revision")
        .acting_as(&admin)
        .form(correction("Satu"))
        .await;
    let id = only_revision().await?.id;

    app.post(format!("/admin/revisions/{id}/publish"))
        .acting_as(&teacher)
        .await
        .assert_status(403);
    app.post(format!("/admin/revisions/{id}/discard"))
        .acting_as(&teacher)
        .await
        .assert_status(403);
    app.get("/admin/export").acting_as(&teacher).await.assert_status(403);
    app.post(format!("/admin/revisions/{id}/review"))
        .acting_as(&teacher)
        .await
        .assert_redirect();
    assert_eq!(only_revision().await?.reviewer_id, Some(teacher.id));

    // Changed words have not been checked, so the review is dropped.
    app.post("/admin/entries/1/revision")
        .acting_as(&admin)
        .form(correction("Dua"))
        .await;
    let revision = only_revision().await?;
    assert_eq!(revision.status, RevisionStatus::Draft);
    assert_eq!(revision.reviewer_id, None);

    Ok(())
}

#[laravel::test]
async fn an_admin_adds_a_new_word(app: Application) -> laravel::Result<()> {
    let admin = person(Role::Admin).await?;
    let before = app.get("/api/v1/stats").await.json()["entries"].as_u64().unwrap();

    app.post("/admin/entries")
        .acting_as(&admin)
        .form(correction("Perkataan baharu"))
        .await
        .assert_redirect();
    let revision = only_revision().await?;
    app.get(format!("/admin/entries/{}", revision.entry_id))
        .acting_as(&admin)
        .await
        .assert_ok();
    app.post(format!("/admin/revisions/{}/publish", revision.id))
        .acting_as(&admin)
        .await;

    let word = app
        .get(format!("/api/v1/words/{}", revision.entry_id))
        .await
        .assert_ok()
        .json();
    assert_eq!(word["malay"], "Perkataan baharu");
    assert_eq!(app.get("/api/v1/stats").await.json()["entries"], before + 1);

    Ok(())
}

#[laravel::test]
async fn publishing_keeps_a_copy_of_the_original(app: Application) -> laravel::Result<()> {
    let admin = person(Role::Admin).await?;
    let before = app.get("/api/v1/words/1").await.json();

    app.post("/admin/entries/1/revision")
        .acting_as(&admin)
        .form(correction("Baharu"))
        .await;
    let draft = only_revision().await?;
    app.post(format!("/admin/revisions/{}/publish", draft.id))
        .acting_as(&admin)
        .await;

    let original = EntryRevision::query()
        .filter(EntryRevision::version.is_null())
        .first()
        .await?
        .expect("the original");
    assert_eq!(original.malay, before["malay"].as_str().unwrap());

    Ok(())
}

#[laravel::test]
async fn discarding_a_new_word_removes_it(app: Application) -> laravel::Result<()> {
    let admin = person(Role::Admin).await?;

    app.post("/admin/entries")
        .acting_as(&admin)
        .form(correction("Sementara"))
        .await;
    let draft = only_revision().await?;
    app.post(format!("/admin/revisions/{}/discard", draft.id))
        .acting_as(&admin)
        .await
        .assert_redirect();

    app.get(format!("/admin/entries/{}", draft.entry_id))
        .acting_as(&admin)
        .await
        .assert_status(404);

    Ok(())
}

#[laravel::test]
async fn the_admin_pages_show_an_entry(app: Application) -> laravel::Result<()> {
    let admin = person(Role::Admin).await?;

    app.get("/admin?query=kitab&language=ms")
        .acting_as(&admin)
        .await
        .assert_ok();
    app.get("/admin/new").acting_as(&admin).await.assert_ok();
    app.get("/admin/entries/1").acting_as(&admin).await.assert_ok();
    app.get("/admin/entries/999999")
        .acting_as(&admin)
        .await
        .assert_status(404);

    Ok(())
}
