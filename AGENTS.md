# Laravel for Go Application

This is a Laravel for Go application that serves a JSON API to a separate client app (a SPA or mobile app), authenticated with bearer tokens. The Go module is `app` (Go 1.27), the framework is `go.laravel.com` v0.1.0, and PostgreSQL is the only database driver. The scaffold's Inertia + React + TypeScript + Tailwind frontend now serves only the welcome and error pages.

The framework is in beta, and its APIs change between releases. Read the docs bundled with the installed version (`.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) instead of relying on memory, web results, or Laravel PHP.

So far the app has its auth module (see Authentication below). The welcome page, the `inspire` command, `ExampleEvent`/`HandleExample`, and the `example-channel` broadcast channel are starter examples. When you build the real feature an example stands in for, remove the example and its registration.

## Project Layout

- `bootstrap/app.go`: application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/`: route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/`: request handler packages, one per resource.
- `models/`: database models, their policies, and `CurrentUser`.
- `actions/`: reusable multi-step domain operations, grouped by domain file (created when first needed).
- `services/`: application services built in `services.New` and accessed via `services.From(ctx)`.
- `frontend/`: links into the client app (`FRONTEND_URL`), reached as `services.From(ctx).Frontend`.
- `commands/`: console commands and scheduled tasks.
- `jobs/`: queued jobs.
- `events/` & `listeners/`: application events and listeners.
- `database/`: migrations, seeders, factories, and schema dumps.
- `resources/js/pages/`: Inertia React page components.
- `tests/feature/`: feature tests and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`; add `-count=1` after changing `.env` or external state, `-race` when touching shared state)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Generators that also register what they create: `laravel make:migration <name>`, `laravel make:job <Name>`, `laravel make:command <name>`
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model, and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Project Decisions

Where the bundled docs' examples differ from this project, follow the project:

- **Policies** live in the model's file, below the model (`models.UpdatePost`), not in a `policies/` package. Translate docs examples such as `policies.UpdatePost(&post)` to `models.UpdatePost(&post)`.
- **The signed-in user** comes from `models.CurrentUser(r)` (the docs also show `r.User[models.User]()`).
- **Domain operations** that span several steps go in the flat `actions/` package (`actions/posts.go`), so they never collide with `handlers/posts`. Root-level packages such as `billing/` or `search/` are for integrations with external systems, built in `services.New`.
- **Middleware** lives in the package of the feature it belongs to (`billing.Subscribed{}`). Never create a package named `middleware`, which collides with `go.laravel.com/middleware`.
- **CRUD routes** use `route.Resource(...)`, which also names them (`posts.index`, `posts.show`, ...). Protect them with `auth.Authenticate{}` on a group; use `auth.RedirectIfAuthenticated{}` for guest-only pages such as login.
- **Web vs API:** features go in `routes/api.go`: stateless JSON, prefixed `/api`, authenticated by bearer token. `routes/web.go` keeps only what a browser must open directly, such as the social-login handshake and the welcome page.

## Authentication

- Each device gets its own bearer token, stored in `access_tokens` as a SHA-256 hash (`models.AccessToken`). There are no session logins: `auth.Session` in the `web` group exists only for the social-login handshake.
- Protect a new endpoint by registering it in the `auth.Via(tokenOwner)` group in `routes/api.go`. For features that need a verified email, add `auth.RequireVerifiedEmail{}` after it (it answers JSON with a `403`).
- Read the user with `models.CurrentUser(r)`, and the current device's token with `r.BearerToken()`.
- `auth.Attempt`, `auth.Login`, `auth.Logout`, and `auth.UpdatePassword` return errors on token routes. Check credentials with `auth.Validate`, and issue or revoke tokens with the functions in `actions/tokens.go`.
- The framework logs out only sessions. Anything that changes a password or takes over an account must revoke tokens too: use `actions.ChangePassword`, `actions.RevokeOtherTokens`, or `actions.RevokeAllTokens`.
- Links in emails open the client app, never the API: build them with `services.From(ctx).Frontend.Mirror(apiLink)`, which gives `FRONTEND_URL` plus the API path without `/api`. The client calls that path under `/api` with the query string unchanged, which signed links depend on.
- `User.Password` is a `*string`, nil for accounts created through social login.
- In tests, use `client.ActingAs(&user)` unless the behavior depends on the current token. It skips the guard, so `r.BearerToken()` is empty. Otherwise use `client.WithToken(issueToken(t, client, &user))` (the helper is in `tests/feature/tokens_test.go`).

## Implementing a Feature

Work in this order. The skill to load for each step is in parentheses.

1. **Read.** Look at sibling files and the installed docs for every framework API you will touch (`writing-laravel-go-apps`).
2. **Schema.** `laravel make:migration create_posts_table`, then fill in the generated file. Never edit a migration that has run outside your machine; write a new one (`database-and-models`).
3. **Model.** `models/post.go`: the struct (json tags, pointer fields for nullable columns, relationship tags), then its policy functions. Add a factory in `database/factories/` (`database-and-models`, `auth-and-authorization`).
4. **Input.** Input structs with a `Rules()` method in the handler package. Never validate into a model (`validation-and-input`).
5. **Handlers.** `handlers/<resource>/<resource>.go` with CRUD verbs only. Each handler reads input, authorizes, acts, and responds.
6. **Logic and side effects.** Move reused multi-step logic to `actions/`, slow or external work to a job, and decoupled reactions to an event and listener (`queues-and-workflows`).
7. **Routes.** Register in `routes/api.go`, inside the token-guarded group unless guests may call it.
8. **Responses.** Return JSON with `web.JSON`, `web.Created` (201), or `web.NoContent` (204). Check that no secret field reaches the client.
9. **Tests.** Add `tests/feature/<resource>_test.go` covering the guest (`401`), unauthorized, invalid-input, and happy paths. Test jobs and listeners in their own files (`testing-laravel-go-apps`).
10. **Verify.** Run everything under Definition of Done.

## Register It or It Never Runs

Laravel for Go discovers nothing on its own. After adding one of these, wire it up:

| Added | Register in |
| --- | --- |
| Migration | `migrations.All` in `database/migrations/migrations.go` (`make:migration` does it) |
| Job | `jobs.All` in `jobs/jobs.go` (`make:job` does it) |
| Listener | `listeners.All` in `listeners/listeners.go`. **A missing listener fails silently.** |
| Console command | `commands.All` in `commands/commands.go` (`make:command` does it); schedule it in `commands/schedule.go` |
| Workflow | `workflows.All`, plus `Workflows: workflows.All` in `bootstrap.Options` and a `workflow.CreateTables` migration |
| Feature flag | `features.All`, plus `Features: features.All` in `bootstrap.Options` |
| Seeder | `seeders.All` in `database/seeders/seeders.go` |
| Service or client | A field on `Services`, built in `services.New` (read env vars there, nowhere else) |
| Route | `routes/web.go`, `routes/api.go`, or `routes/channels.go` |

## Footguns

- Relationships never lazy-load. Reading `post.User.Name` without `.With("user")` panics, and ranging over an unloaded `has_many` silently finds nothing.
- Pass `r` or `ctx` to every query and HTTP call. Read the time with `date.Now(ctx)`, never `time.Now()`, and never `time.Sleep` in jobs or workflows.
- Don't start bare goroutines: a panic there kills the process. Use `r.Background` for best-effort work and a queued job for work that must happen.
- Every request shares the services, so each must be goroutine-safe and hold no per-request state.
- A broadcast channel callback that returns `true` admits guests (the starter `example-channel` does this). Check the user.
- Hiding a link or button is not authorization. The handler must call `auth.Authorize`, and should return `404` rather than `403` when a record's existence must not leak.
- Never build SQL, shell commands, or file paths from user input. Allow-list user-chosen sort columns.
- Mark secret model fields `json:"-"`, put no secrets in `VITE_*` variables, and set `APP_DEBUG=false` in production.
- Use `numeric.Decimal` for money, never `float64`.

## Definition of Done

```sh
gofmt -w . && go vet ./...
go test ./...                          # needs PostgreSQL whose user can create databases
npm run types:check && npm run check   # when resources/ changed
```

Report failing checks with their output rather than handing off red work. Don't create documentation files nobody asked for.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps`: locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models`: models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input`: typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization`: session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows`: queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps`: writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend`: building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
