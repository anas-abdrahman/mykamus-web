use laravel::console::{Console, command};
use laravel::model::create;

use crate::models::{Role, User};

const SHORTEST_PASSWORD: usize = 10;

/// Create a person who may work on the dictionary...
#[command("admin:create")]
async fn admin_create(console: &mut Console) -> laravel::Result<()> {
    let name = console.ask("Name").required(true).await?;
    let email = console.ask("Email address").required(true).await?.trim().to_lowercase();
    let role = if console.confirm("Admin (no means teacher)?").default(true).await? {
        Role::Admin
    } else {
        Role::Teacher
    };
    let password = console
        .password("Password (at least 10 characters)")
        .required(true)
        .validate(|password: &String| {
            if password.len() >= SHORTEST_PASSWORD {
                Ok(())
            } else {
                Err("Use at least 10 characters.".to_string())
            }
        })
        .await?;

    create!(User {
        name: &name,
        email: &email,
        password: &password,
        role: role,
    })
    .await?;

    console.info("Saved.");

    Ok(())
}
