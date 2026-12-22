# go-services

`go-services` is an integration runtime for Go applications that need to connect to third party providers (OAuth2, API key/PAT, HMAC, mTLS/basic, AWS SigV4), persist credentials safely, execute provider operations, and process webhook/sync lifecycles.

It is designed as a backend package and not as a standalone API server.

## Status

- Current release: `v0.5.0`
- API stability: pre-`v1.0.0` (breaking changes are still possible)

## What This Package Does

- Manages connection lifecycle: `Connect`, callback completion, refresh, revoke, and re consent.
- Persists integration state: connections, credentials, subscriptions, sync cursors, installations, grant snapshots/events, lifecycle outbox, and webhook deliveries.
- Enforces capability access based on granted permissions.
- Executes provider operations with transport abstraction, request signing, idempotency keys, retry policies, and optional adaptive rate limit policy.
- Supports inbound webhook dispatch with claim/complete/fail idempotency semantics.
- Supports embedded auth primitives (for providers that implement it), including session token validation, replay protection, and token exchange orchestration.
- Exposes command/query handlers and facade wiring for integration with `go-command`.

## When To Use It

Use `go-services` when you need one place to standardize:

- Multi provider auth and credential lifecycle.
- Secure credential storage and key rotation compatibility.
- Provider call execution behavior (timeouts, retries, signing, rate limit state).
- Webhook and sync processing with durable state and recovery.
- Integration specific observability signals.

## When Not To Use It

- You only need direct one off HTTP calls to a single provider.
- You do not want database backed integration state.
- You want a fully hosted integration platform instead of embedding runtime primitives in your app.

## Security and Secrets

Credential payloads are codec encoded and encrypted before persistence. A `SecretProvider` is required for credential persistence operations.

Included secret provider implementations:

- `security.AppKeySecretProvider`: local **AES-GCM** encryption with key id/version metadata.
- `security.KMSSecretProvider`: envelope encryption via external KMS client.
- `security.VaultSecretProvider`: envelope encryption via external Vault client.
- `security.FailoverSecretProvider`: primary/fallback provider policy with diagnostics (`strict_fail` or `fallback_allowed`).
- Key rotation windows and decrypt-compatibility controls are available for KMS/Vault providers.

## Observability and Reliability

- Structured operation logging and metrics are emitted by core service paths.
- Default metric names include:
  - `services.<operation>.total`
  - `services.<operation>.duration_ms`
- Common operation tags include `operation`, `status`, `provider_id`, `scope_type`, `scope_id`, `connection_id`.
- Lifecycle outbox dispatcher supports claim/ack/retry with bounded backoff and max attempts.
- Webhook delivery processing uses explicit claim state transitions (`pending/retry_ready -> processing -> processed|dead`) to support retry safe recovery.
- Runbook: `docs/runbooks/services_failure_modes.md`

### Credential and refresh errors

Use `errors.Is(err, core.ErrActiveCredentialNotFound)` to identify an empty active-credential lookup. The SQL store returns database errors separately. Use `errors.Is(err, core.ErrOAuthInvalidGrant)` for an explicit OAuth `invalid_grant` response. For the original OAuth code and HTTP status, use `errors.AsType[*core.OAuthTokenError](err)`. Treat provider descriptions as private diagnostics.

`RunRefreshWithRetry` stops on a confirmed missing credential or invalid grant and requests reauthentication. HTTP 408, 429 and 5xx token responses and OAuth `temporarily_unavailable` or `server_error` keep the retry budget. Existing provider error categories, codes and legacy messages remain supported. The default mapper preserves these causes through wrapping. Custom error mappers should retain the original cause.

## Built-in Providers

Factory functions are exported at package root:

- `GitHubProvider`
- `GmailProvider`
- `DriveProvider`
- `DocsProvider`
- `CalendarProvider`
- `ShopifyProvider`
- `InstagramProvider`
- `FacebookProvider`
- `TikTokProvider`
- `PinterestProvider`
- `GoogleShoppingProvider`
- `AmazonProvider`
- `SalesforceProvider`
- `WorkdayProvider`

You can also register custom providers through `core.Registry`.

## Install

```bash
go get github.com/goliatone/go-services@latest
```

## Quick Start

### 1. Apply embedded migrations

`go-services` embeds Postgres and SQLite migrations:

- `services.GetMigrationsFS()`
- `migrations.Filesystems()`
- `migrations.Register(...)`
- `migrations.SourceLabel`
- `migrations.SourceDescriptorForDialect(...)`
- `migrations.VerifySQLSchema(...)`
- `migrations.VerifyOAuthStorageSchema(...)`

```go
import (
	"context"
	"io/fs"

	servicemigrations "github.com/goliatone/go-services/migrations"
)

_, err := servicemigrations.Register(
	context.Background(),
	func(ctx context.Context, dialect string, source string, fsys fs.FS) error {
		return myMigrationRunner.Register(ctx, dialect, source, fsys)
	},
	servicemigrations.WithDialectSourceLabel(servicemigrations.SourceLabel),
	servicemigrations.WithValidationTargets(
		servicemigrations.DialectPostgres,
		servicemigrations.DialectSQLite,
	),
)
```

After applying migrations, verify the expected services schema:

```go
if err := servicemigrations.VerifySQLSchema(ctx, db); err != nil {
	return err
}

// Narrow OAuth storage diagnostic, not a full services schema check.
if err := servicemigrations.VerifyOAuthStorageSchema(ctx, db); err != nil {
	return err
}
```

Consumers that build a composed migration graph can adapt the neutral source descriptor without importing a `go-persistence-bun` adapter from this package:

```go
descriptor, err := servicemigrations.SourceDescriptorForDialect(servicemigrations.DialectPostgres)
if err != nil {
	return err
}

err = myMigrationRunner.Register(ctx, descriptor.Dialect, descriptor.Label, descriptor.Root)
```

For source-stable ordered composition, treat source keys and explicit order values as released ABI once deployed. The app or shared composition layer owns source dependency edges and order values; `go-services` only identifies its own source. Existing ordered-source APIs may still be positional by registration order, so inserting a new source before released app-local migrations requires a compatibility plan.

Future-facing source-stable composition should adapt the descriptor into the composition layer's source type:

```go
descriptor, err := servicemigrations.SourceDescriptorForDialect(servicemigrations.DialectSQLite)
if err != nil {
	return err
}

source := SourceStableMigrationSource{
	Name:              descriptor.Name,
	Key:               descriptor.Key,
	Label:             descriptor.Label,
	Order:             30, // owned by the app or shared composition layer
	Dialect:           descriptor.Dialect,
	Root:              descriptor.Root,
	ValidationTargets: descriptor.ValidationTargets,
}
```

For combined installs, the consuming app or composition layer decides the source graph. A common app may run `go-auth -> go-users -> go-services -> app-local`, while shared layers such as `go-admin` can adapt the descriptor and own any service-module edges.

Standalone installs should only register `go-services` (source label: `go-services`) and still validate both `postgres` and `sqlite` targets.

Migration matrix tests are in `./migrations`:

- SQLite runs by default.
- Postgres is opt-in with `GO_SERVICES_TEST_POSTGRES_DSN`.

### 2. Build a service with stores, secrets, and providers

```go
package main

import (
	"context"
	"log"

	services "github.com/goliatone/go-services"
	"github.com/goliatone/go-services/core"
	"github.com/goliatone/go-services/providers/github"
	"github.com/goliatone/go-services/security"
	sqlstore "github.com/goliatone/go-services/store/sql"
	"github.com/uptrace/bun"
)

func newService(db *bun.DB) (*services.Service, error) {
	secretProvider, err := security.NewAppKeySecretProviderFromString("replace-with-secret-key-material")
	if err != nil {
		return nil, err
	}

	repositoryFactory, err := sqlstore.NewRepositoryFactoryFromDB(db)
	if err != nil {
		return nil, err
	}

	githubProvider, err := services.GitHubProvider(github.Config{
		ClientID:     "github-client-id",
		ClientSecret: "github-client-secret",
	})
	if err != nil {
		return nil, err
	}

	registry := core.NewProviderRegistry()
	if err := registry.Register(githubProvider); err != nil {
		return nil, err
	}

	return services.NewService(
		services.DefaultConfig(),
		services.WithPersistenceClient(db),
		services.WithRepositoryFactory(repositoryFactory),
		services.WithSecretProvider(secretProvider),
		services.WithRegistry(registry),
	)
}

func main() {
	var db *bun.DB // initialize this with your Bun database connection

	svc, err := newService(db)
	if err != nil {
		log.Fatal(err)
	}

	begin, err := svc.Connect(context.Background(), services.ConnectRequest{
		ProviderID:  "github",
		Scope:       core.ScopeRef{Type: "user", ID: "usr_123"},
		RedirectURI: "https://app.example.com/integrations/callback",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("send user to provider auth URL: %s", begin.URL)
}
```

## Embedded Auth (Shopify)

`go-services` supports a dedicated embedded auth contract:

- `core.EmbeddedAuthRequest`
- `core.EmbeddedAuthResult`
- `Service.AuthenticateEmbedded(ctx, req)`

Shopify providers implement this when configured with app credentials (`client_id`, `client_secret`), and the flow performs:

1. App Bridge session JWT validation (`HS256` + claim checks).
2. Replay claim (`provider + shop + jti`) with TTL.
3. Shopify token exchange for offline/online access tokens.

Hybrid constructor (OAuth auth code + embedded auth):

```go
provider, err := services.ShopifyProvider(shopify.Config{
	Mode:         shopify.ModeHybrid, // default when omitted
	ClientID:     "shopify-client-id",
	ClientSecret: "shopify-client-secret",
	ShopDomain:   "merchant-shop",
})
if err != nil {
	return err
}
```

Embedded only constructor (embedded auth only):

```go
provider, err := shopify.NewEmbedded(shopify.EmbeddedConfig{
	ClientID:     "shopify-client-id",
	ClientSecret: "shopify-client-secret",
})
if err != nil {
	return err
}
```

In embedded only mode, OAuth auth code methods (`BeginAuth`, `CompleteAuth`, `Refresh`) intentionally return an unsupported error.

Embedded auth call example:

```go
result, err := svc.AuthenticateEmbedded(ctx, services.EmbeddedAuthRequest{
	ProviderID:   "shopify",
	Scope:        core.ScopeRef{Type: "org", ID: "org_123"},
	SessionToken: sessionJWTFromAppBridge,
	RequestedTokenType: services.EmbeddedRequestedTokenTypeOffline,
})
if err != nil {
	return err
}
_ = result.Credential.AccessToken
```

## GitHub repository discovery search

GitHub's `core.TrackerProvider.DiscoverTrackerScopes` accepts optional `TrackerDiscoveryRequest.Search` to match a trimmed, case-insensitive literal owner or repository name within the credential's authenticated inventory. Empty search keeps existing browsing and numeric cursors. Terms must be valid UTF-8 with at most 256 characters after trimming.

```go
page, err := trackerProvider.DiscoverTrackerScopes(ctx, core.TrackerDiscoveryRequest{
    ConnectionID: connectionID,
    Search:       "widgets",
    Limit:        50,
})
```

Each search call fetches at most three inventory pages of 100 repositories and returns up to 50 matches by default (100 maximum). `HasMore` means inventory remains to be scanned, including when `Items` is empty. Continue with the returned `NextCursor` and the same connection, search and effective limit; clear the cursor when changing the search. Only exhaustion establishes that no further match exists. A failed call returns no successful partial page; retry its original cursor.

Search cursors expire after 15 minutes and are bound to the provider instance, endpoint, query and resolved credential state. Restarting the provider or changing tokens/grants requires restarting the search; handle `core.TrackerErrorCursorInvalid` accordingly. Inventory is not a snapshot, so callers should deduplicate by repository identity and revalidate selection permissions. Reuse the provider instance across requests. Neither credentials nor endpoints are included in cursor payloads.

Linear, Jira, GitHub Projects scope discovery and all tracker schema discovery reject nonempty search with `core.TrackerErrorSearchUnsupported`. Repository search does not implement GitHub query syntax or search unrelated public repositories.

## Package Map

- `core`: domain contracts, service orchestration, permission/rate limit/runtime logic.
- `providers`: built in provider implementations.
- `store/sql`: Bun backed repositories and stores.
- `security`: encryption/secret providers and key rotation helpers.
- `transport`: REST/GraphQL/protocol transport adapters and resolver registry.
- `webhooks`, `inbound`, `sync`: webhook processing and sync orchestration.
- `command`, `query`, `facade`: command/query handlers and grouped facade access.
- `adapters`: compatibility adapters for `go-command`, `go-job`, and `go-logger`.
- `migrations`: migration filesystem discovery and registration helpers.

## Additional Docs

- `CHANGELOG.md`
- `docs/identity_profiles.md`
- `docs/runbooks/services_failure_modes.md`
- `docs/shopify_embedded_auth_plan.md`
