<div align="center" style="margin: 24px 0 72px; padding: 0 0 40px;">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/logo-dark.svg">
    <img alt="Avnora" src=".github/assets/logo-light.svg" height="56">
  </picture>
</div>

<h2>About AvnoraGo</h2>

> **Note:** This repository contains the core code of the AvnoraGo framework. If you want to build an application using AvnoraGo, start with the [Quick Start](#quick-start).

**AvnoraGo is a full-stack Go framework for building ambitious web applications.**

Zero-dependency standard-library Go framework following the **AvnoraPHP** architecture pattern: core capabilities live in `core/`, controllers in `app/controllers/`, models in `app/models/`, and routes in `routes/`.

---

## Quick Start

```sh
go test ./...
go run . serve
```

## Core Capabilities

- **Router & Middleware:** Named and dynamic routes, groups, global middleware, route middleware, and structured request contexts.
- **Database & Models:** Standard `User`, `EmailLog`, and `SystemSetting` models.
- **Migrations:** SQL migrations with `Migrator`, including the standard users, email logs, and settings tables.
- **Auth & Security:** JWT, TOTP, HMAC helpers, security headers, CORS, auth, CSRF, idempotency, rate-limit, and role middleware.
- **Application Tooling:** Built-in HTTP server, CLI generators, health checks, cache, events, metrics, locks, circuit breakers, search, and OpenAPI helpers.

## Project Structure

```text
app/
  controllers/       Application controllers
  middlewares/       Application middleware aliases
  models/             User, EmailLog, SystemSetting
core/                 Framework kernel and services
core/middlewares/     Auth, CORS, CSRF, idempotency, rate-limit, role
migrations/           Versioned SQL migrations
routes/               HTTP routes
tests/                Framework and parity tests
```

## Models & Migrations

The initial migration creates the standard `users`, `email_logs`, and `system_settings` tables.

```go
db, err := sql.Open("sqlite", "storage/db/database.sqlite")
migrator := core.NewMigrator("migrations")
// apply pending migrations, then query app/models
```

## License

MIT ? see [LICENSE](LICENSE).
