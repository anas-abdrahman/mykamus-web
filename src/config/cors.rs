use laravel::config;
use laravel::config::cors::{Allowed, Cors};
use laravel::time::ToSpan;

#[config::section]
fn cors() -> Cors {
    Cors {
        paths: vec!["api/*".to_owned()],
        methods: Allowed::Any,
        origins: Allowed::Any,
        origin_patterns: Vec::new(),
        headers: Allowed::Any,
        exposed_headers: ["x-ratelimit-limit", "x-ratelimit-remaining", "retry-after"]
            .map(|name| name.parse().expect("a valid header name"))
            .to_vec(),
        max_age: Some(1.hours().into()),
        credentials: false,
    }
}
