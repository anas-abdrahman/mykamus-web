use laravel::http::{Middleware, Next};
use laravel::prelude::*;

/// Tells browsers and proxies not to keep a "not found" answer. During a deploy a new page can ask for a file before the
/// server that answers has it, and a cached 404 would then break that page for hours.
pub struct NeverCacheMissing;

impl Middleware for NeverCacheMissing {
    async fn handle(&self, request: Request, next: Next) -> laravel::Result<Response> {
        let response = next.run(request).await;

        if response.status() == 404 {
            return Ok(response.with_header("cache-control", "no-store"));
        }

        Ok(response)
    }
}
