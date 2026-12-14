@AGENTS.md

# MyKamus Web

The Arabic–Malay–English dictionary: website, public API and the admin where it is corrected. Built on Laravel for Go.

## Layout

The layout is Laravel for Go's own (see its directory structure doc): its standard packages stay at the root, and
the application's own code is grouped by part of the product, two levels deep at most.

| Path | Holds |
| --- | --- |
| `routes` | Which address reaches which handler. Public pages have no session or cookies |
| `handlers` | HTTP only, one package per resource with `Index`, `Show`, `Store`, `Update`, `Destroy` |
| `policies` | Who may use a route; the rules themselves are also checked in `community` |
| `models`, `database` | Data and migrations. Never edit a migration that has been deployed. `database/repository` is the way to the sqlc queries |
| `dictionary` | Reading and writing entries, search, import |
| `dictionary/editorial` | The life of a change: draft, review, publish (business rules) |
| `dictionary/relations`, `dictionary/ogimage` | Verified word relations; the share pictures |
| `linguistics/<language>/…` | Language engines, one folder per language: `linguistics/arabic/sarf` now; nahu, i'rab, and Malay and English grammar later go beside it |
| `learning/assessment`, `learning/progress` | Quiz grading and attempts; lesson progress, streaks, review cards |
| `community` | Accounts and roles, what members write, word lists, reference knowledge, moderation, notifications |
| `integrations/claude`, `integrations/firebase` | Outside services: Claude suggestions for staff only; Google sign-in tokens |
| `resources/js` | Pages and components (public in English, admin and word lists in Malay) |

Check before finishing: `gofmt -l .`, `go vet ./...`, `go test ./...`, `npm run check`, `npm run types:check`.

## Go coding standards (set by the owner)

Write clean, idiomatic, maintainable and reusable Go.

1. Follow Go best practices and official conventions.
2. Simple, modular architecture with clear separation of concerns.
3. Apply Clean Architecture pragmatically; avoid overengineering.
4. SOLID, DRY, KISS and YAGNI where appropriate.
5. Use design patterns only when genuinely needed.
6. Dependency injection and reusable components.
7. Keep handlers, services and data access separate.
8. Small, focused functions that are easy to understand.
9. Handle errors explicitly; never silently ignore them.
10. No duplicated logic, unnecessary abstractions or global mutable state.
11. Care for performance, security, concurrency safety and scalability.
12. Unit and integration tests for important behaviour.
13. gofmt, go vet and golangci-lint.
14. Document complex logic and business rules.

**Golden rule:** simplicity, readability, reusability and maintainability first. Never overengineer.

## Rules of this product

- The Android app and third parties use `/api/v1`: do not break its shapes.
- Entry ids never change (people save them as favourites).
- Nothing AI-written is published without a person checking it.
