//! The picture shown when a word is shared (WhatsApp, Telegram, X, Facebook ...).
//!
//! Each card is drawn as an SVG and turned into a PNG with `resvg`, using the same fonts as the website.

use std::collections::HashMap;
use std::path::PathBuf;
use std::sync::{Arc, Mutex, OnceLock};

use resvg::{tiny_skia, usvg};

use crate::dictionary::Entry;

pub const WIDTH: u32 = 1200;
pub const HEIGHT: u32 = 630;

/// How many finished pictures are kept in memory. The dictionary never changes, so a picture is drawn once.
const KEPT: usize = 1500;

/// A card for one dictionary entry, as PNG bytes. Pictures are drawn once and kept.
pub fn for_entry(entry: &Entry) -> Option<Arc<Vec<u8>>> {
    static KEPT_PICTURES: OnceLock<Mutex<HashMap<u32, Arc<Vec<u8>>>>> = OnceLock::new();
    let kept = KEPT_PICTURES.get_or_init(Default::default);

    if let Some(picture) = kept.lock().ok()?.get(&entry.id) {
        return Some(picture.clone());
    }

    let picture = Arc::new(draw(&entry_svg(entry))?);
    let mut kept = kept.lock().ok()?;
    if kept.len() >= KEPT {
        kept.clear();
    }
    kept.insert(entry.id, picture.clone());

    Some(picture)
}

/// The card for the home page and any page without a word of its own.
pub fn for_site() -> Option<Arc<Vec<u8>>> {
    static PICTURE: OnceLock<Option<Arc<Vec<u8>>>> = OnceLock::new();

    PICTURE.get_or_init(|| draw(&site_svg()).map(Arc::new)).clone()
}

fn base_path() -> PathBuf {
    std::env::var("APP_BASE_PATH").map(PathBuf::from).unwrap_or_default()
}

fn draw(svg: &str) -> Option<Vec<u8>> {
    static FONTS: OnceLock<usvg::FontdbResolver> = OnceLock::new();
    let fonts = FONTS.get_or_init(|| {
        usvg::FontdbResolver::new(|| {
            let mut database = usvg::fontdb::Database::new();
            for name in ["amiri_regular", "poppins_medium", "poppins_semibold", "poppins_bold"] {
                let _ = database.load_font_file(base_path().join(format!("public/fonts/{name}.ttf")));
            }
            database
        })
    });

    let options = usvg::Options {
        resources_dir: Some(base_path().join("public/img")),
        ..Default::default()
    };
    let resolvers = usvg::Resolvers {
        font: fonts,
        ..Default::default()
    };
    let tree = usvg::Tree::from_str(svg, &options, &resolvers).ok()?;

    let mut picture = tiny_skia::Pixmap::new(WIDTH, HEIGHT)?;
    resvg::render(&tree, tiny_skia::Transform::identity(), &mut picture.as_mut());

    picture.encode_png().ok()
}

fn escape(text: &str) -> String {
    text.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;")
}

/// At most `most` characters, ending in an ellipsis when the text was cut.
fn shorten(text: &str, most: usize) -> String {
    if text.chars().count() <= most {
        return text.to_string();
    }

    let cut: String = text.chars().take(most.saturating_sub(1)).collect();

    format!("{}…", cut.trim_end_matches([',', ' ', ';']))
}

/// The look shared by every card: sky gradient, soft waves, the logo and the name.
fn frame(content: &str) -> String {
    format!(
        r##"<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="{WIDTH}" height="{HEIGHT}" viewBox="0 0 {WIDTH} {HEIGHT}">
  <defs>
    <linearGradient id="sky" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="#D9EDFF"/><stop offset="0.45" stop-color="#F7FAFF"/><stop offset="1" stop-color="#AECDF0"/>
    </linearGradient>
    <clipPath id="tile"><rect x="64" y="52" width="76" height="76" rx="20"/></clipPath>
  </defs>
  <rect width="{WIDTH}" height="{HEIGHT}" fill="url(#sky)"/>
  <path fill="#38A6E8" fill-opacity=".16" d="M0,470 C240,400 420,520 640,470 C860,420 1020,360 1200,400 L1200,630 L0,630 Z"/>
  <path fill="#1265C8" fill-opacity=".22" d="M0,540 C260,490 460,580 700,540 C900,506 1060,470 1200,490 L1200,630 L0,630 Z"/>
  <image href="logo.jpg" x="64" y="52" width="76" height="76" clip-path="url(#tile)"/>
  <text x="160" y="104" font-family="Poppins" font-weight="700" font-size="40" fill="#0B2A55">MyKamus</text>
  <text x="1136" y="104" text-anchor="end" font-family="Poppins" font-weight="600" font-size="22" fill="#1265C8" letter-spacing="1">ARAB · MELAYU · ENGLISH</text>
  {content}
</svg>"##
    )
}

fn entry_svg(entry: &Entry) -> String {
    let arabic = if entry.form.is_empty() {
        entry.arabic.clone()
    } else {
        format!("{} : {}", entry.arabic, entry.form)
    };
    // Longer words get a smaller size so they stay inside the card.
    let size = match arabic.chars().count() {
        0..=12 => 150,
        13..=22 => 110,
        23..=34 => 80,
        _ => 60,
    };
    let arabic = escape(&shorten(&arabic, 60));
    let malay = escape(&shorten(&entry.malay, 52));
    let english = escape(&shorten(&entry.english, 52));

    frame(&format!(
        r##"<text x="600" y="320" text-anchor="middle" direction="rtl" font-family="Amiri" font-size="{size}" fill="#0B2A55">{arabic}</text>
  <rect x="150" y="372" width="900" height="2" fill="#1265C8" fill-opacity=".25"/>
  <text x="170" y="430" font-family="Poppins" font-weight="600" font-size="20" fill="#1265C8" letter-spacing="2">MELAYU</text>
  <text x="170" y="480" font-family="Poppins" font-weight="600" font-size="42" fill="#0B2A55">{malay}</text>
  <text x="170" y="532" font-family="Poppins" font-weight="600" font-size="20" fill="#1265C8" letter-spacing="2">ENGLISH</text>
  <text x="170" y="582" font-family="Poppins" font-weight="500" font-size="42" fill="#0B2A55">{english}</text>"##
    ))
}

fn site_svg() -> String {
    frame(
        r##"<text x="600" y="285" text-anchor="middle" direction="rtl" font-family="Amiri" font-size="170" fill="#0B2A55">قاموس</text>
  <text x="600" y="410" text-anchor="middle" font-family="Poppins" font-weight="700" font-size="52" fill="#0B2A55">Arabic · Malay · English dictionary</text>
  <text x="600" y="472" text-anchor="middle" font-family="Poppins" font-weight="500" font-size="30" fill="#1265C8">More than 79,000 entries · Free API for developers</text>"##,
    )
}
