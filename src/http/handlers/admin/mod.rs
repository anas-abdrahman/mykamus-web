pub mod entries;
pub mod exports;
pub mod publications;
pub mod reviews;
pub mod revisions;
pub mod sessions;

use laravel::head::{self, Head, Robots};
use laravel::inertia::{self, Page, Props};

/// An admin page: titled, kept out of search engines, and drawn in the browser only. Rendering it on the server would
/// gain nothing, and during development it would add the admin stylesheet to the public pages.
fn private_page(component: &'static str, title: impl Into<String>, props: Props) -> Page {
    head::merge(
        Head::new()
            .title(title.into())
            .robots([Robots::NoIndex, Robots::NoFollow]),
    );

    inertia::render(component, props).without_ssr()
}
