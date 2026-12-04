# AGENTS.md

Guidance for AI coding agents (and humans) working on **mgc-sdk-go**, the official Go SDK for [Magalu Cloud](https://magalu.cloud).
Read this file before changing code. For the user-facing docs see [README.md](README.md); for the contribution process see [CONTRIBUTING.md](CONTRIBUTING.md).

## TL;DR

```bash
go build ./...                                   # must compile
gofmt -l .                                       # must print nothing (CI: go-checks.yml)
go vet ./...                                     # must be clean      (CI: go-checks.yml)
go test -race ./...                              # must pass          (CI: unit-tests.yml)
go test -race -cover ./<package>/                # while iterating on one product
```

- Module: `github.com/MagaluCloud/mgc-sdk-go` — Go version in `go.mod` (currently 1.25.x).
- Only runtime dependencies: `minio-go` (object storage) and `yaml.v3`. Do **not** add dependencies without a strong reason.
- Public API is semver'd and tagged (`vX.Y.Z`, released by `.github/workflows/release.yml`). Breaking a public signature means a breaking release — avoid it, and call it out in the PR when unavoidable.
- `CODEOWNERS`: `@MagaluCloud/terraform-cli-devs` reviews every PR. This SDK is the foundation of the Terraform provider and of the MGC CLI v2 (not released yet), so changes ripple out. The current CLI (v1) does not use this SDK: it has its own implementation driven by the OpenAPI specs.

## Repository layout

```
client/              CoreClient, Config + Option funcs, regions (MgcUrl), CallOptions, error types
internal/http/       mgc_http: NewRequest, Do (retry/backoff/decoding), ExecuteSimpleRequest[WithRespBody], WithCallOptions
internal/retry/      ShouldRetry (5xx, 429) and exponential backoff
internal/utils/      shared constants (CannotBeEmpty) and LocalDateTimeWithoutZone
helpers/             public helpers: pointer constructors (StrPtr, IntPtr, ...), QueryParams, generic paginated response types
<product>/           one package per Magalu Cloud product (see below)
cmd/examples/<pkg>/  runnable examples, one main.go per product (read MGC_API_TOKEN from env)
docs/                Sphinx/ReadTheDocs generator (docs/main_generator.py lists the documented packages)
.github/workflows/   go-checks (gofmt + vet), unit-tests (race + coverage -> SonarCloud), release
```

Product packages and the services they expose:

| Package | Base path | Endpoint | Services (`client.X()`) |
|---|---|---|---|
| `audit` | `/audit` | regional | Events, EventTypes |
| `availabilityzones` | `/profile` | global | AvailabilityZones |
| `blockstorage` | `/volume` | regional | Volumes, Snapshots, VolumeTypes, Schedulers |
| `compute` | `/compute` | regional | Instances, InstanceTypes, Images (incl. custom images), Snapshots |
| `containerregistry` | `/container-registry` | regional | Registries, Repositories, Images, Credentials, ProxyCaches, Users, Members, Scans |
| `dbaas` | `/database` | regional | Instances, InstanceTypes, Engines, Replicas, Clusters, Parameters, ParametersGroup |
| `iam` | `/iam/api/v1` | global | Members, Roles, Permissions, AccessControl, ServiceAccounts, Scopes |
| `kubernetes` | `/kubernetes` | regional | Clusters, Nodepools, Flavors, Versions |
| `lbaas` | `/load-balancer` | regional | NetworkLoadBalancers, NetworkListeners, NetworkBackends, NetworkBackendTargets, NetworkHealthChecks, NetworkCertificates, NetworkACLs |
| `network` | `/network` | regional | VPCs, Subnets, SubnetPools, Ports, SecurityGroups, Rules, PublicIPs, NatGateways, VpcsRoutes, VpcsPeerings |
| `objectstorage` | S3 (minio) | `*.magaluobjects.com` | Buckets, Objects |
| `sshkeys` | `/profile` | global | Keys |
| `tag` | `/tags` | global | Tags, Values, ResourceTypes, Resources |

## Architecture

1. The user builds **one** `*client.CoreClient` with `client.NewMgcClient(opts...)` (API key via `client.WithAPIKey`, or `client.WithJWToken`; region via `client.WithBaseURL(client.BrSe1|BrNe1)`; default is `BrSe1`).
2. Each product package exposes `New(core *client.CoreClient, opts ...ClientOption) *<Product>Client`. The product client embeds `*client.CoreClient` and has a private `newRequest` that prefixes `DefaultBasePath`.
3. Each resource is a service: a public `XService` interface, a private `xService struct{ client *<Product>Client }`, and an accessor `func (c *<Product>Client) X() XService`.
4. Service methods call `mgc_http.ExecuteSimpleRequestWithRespBody[T]` (decodes a response body) or `mgc_http.ExecuteSimpleRequest` (no body, e.g. 204). For custom headers/query handling build the request with `newRequest` and call `mgc_http.Do` directly.
5. `mgc_http.Do` handles: timeout, retries on network errors / 5xx / 429 with backoff, `X-Request-ID` from `ctx.Value(client.RequestIDKey)`, JSON or YAML decoding. A non-2xx response becomes `*client.HTTPError`; exhausted retries become `*client.RetryError`. **A `null` JSON body is an error** (`response body is null`).
6. **Project scoping**: `client.CallOptions{ProjectID: "..."}` sets the `X-Project-Id` header. It is the first parameter after `ctx` in `blockstorage`, `compute` (instances, snapshots, custom images) and `kubernetes` (clusters, nodepools). Wire it with `mgc_http.WithCallOptions(s.client.newRequest, callOpts)` or `callOpts.Apply(req)`. New regional services that the API scopes per project should accept `callOpts client.CallOptions` too.

## How to add a new product

Copy the shape of a recent, clean package — **`tag/`** (global) or **`network/vpcs_routes.go`** / **`blockstorage/`** (regional) — instead of inventing a new one.

1. `mkdir <product>` with:
   - `client.go` — package doc comment, `DefaultBasePath`, `<Product>Client` embedding `*client.CoreClient`, `ClientOption`, `New` (return `nil` when `core == nil`), private `newRequest`, one accessor per service.
   - `<resource>.go` — types (requests/responses), `XService` interface with doc comments, implementation.
   - `<resource>_test.go` and `client_test.go` — see Testing.
2. Add `cmd/examples/<product>/main.go` (reads `MGC_API_TOKEN` from the environment, never a literal token).
3. Add the package to the **Supported products** table in `README.md` and to the table above.
4. Add the package to `go_modules` in `docs/main_generator.py`.
5. Run the TL;DR commands.

### How to add an endpoint / field to an existing product

- New method: add it to the service interface **and** the implementation; adding a method to an exported interface is technically breaking for anyone who implements it (mocks) — acceptable, but mention it in the PR.
- New optional request field: pointer type + `omitempty` (`Field *string \`json:"field,omitempty"\``). Required fields: value type, no `omitempty`.
- New response field: pointer when the API may return `null` / omit it.
- Never rename or remove exported identifiers in a minor release; deprecate with a `// Deprecated:` comment instead.

## Before coding: validate the OpenAPI spec

The source of truth is the product's OpenAPI spec (for most products, `specs/<product>.jaxyendy.openapi.json|yaml` in the `magalu` repository; check which branch you are on, as endpoints still in development only exist on the feature branch). New resources are often copy-pasted from a sibling resource in the spec, so compare against the two closest siblings before implementing and report findings to the product team **before** writing code:

- the create response references *another* resource's schema (and therefore the wrong status enum);
- delete declares a response body while sibling deletes return 202/204 empty;
- get-by-id returns fewer fields than the list item;
- the list returns `meta.page` but declares no pagination query params;
- missing 404 on by-id operations; `anyOf [T, null]` fields that must become pointers.

If the spec is wrong in a way the SDK can absorb without breaking the API contract (wrong enum, delete with body), fix it in the SDK and note the deviation in the PR. If the API itself behaves that way, the SDK follows the API.

## Contract rules (what consumers depend on)

The Terraform provider (and the upcoming CLI v2) build resource lifecycles on these shapes; a wrong choice here cannot be fixed downstream.

1. **`Create` (new methods)** returns `(*<Resource>CreateResponse, error)` with the **id and status**, as in `network/vpcs_routes.go` and `network/vpcs_peerings.go`. Many older methods return `(string, error)`; don't convert them (breaking), just don't add more.
2. **`Delete`** returns `error` via `mgc_http.ExecuteSimpleRequest`, even when the spec declares a body. (`sshkeys.Delete` returning `*SSHKey` is a legacy exception.) Don't swallow 404 — the caller decides whether "already gone" is success.
3. **Updatable fields in PATCH/merge requests are pointers** (`*string`, `*int`, `*[]T`) with `omitempty`: `nil` means "leave it", `&""` means "clear it". `string` + `omitempty` makes a field impossible to clear. See `kubernetes/nodepool.go` (`PatchNodePoolRequest`).
4. **Status/enums** are named string types with exported constants **from the resource's own domain** (`lbaas/enums.go`, `network.RouteStatus`, `network.VpcsPeeringStatus`) — never a bare `string`, never another resource's enum.
5. **Optional response fields** whose absence differs from the zero value are pointers; fields the API always returns (id, name, status) are values.
6. **Errors must stay reachable with `errors.As`**: any new error type that wraps another implements `Unwrap() error`. Changing which status codes are retried changes the error shape consumers see (`*HTTPError` vs `*RetryError`) and is a breaking change. Known debt: `RetryError` has no `Unwrap` yet.
7. **Breaking changes** (removing/renaming exported symbols, changing signatures or field types, changing retry policy, paths or defaults) must be called out in the PR and in the release notes. Adding an optional field, a method or an enum constant is not breaking.
8. **Scope discipline**: implement what was requested. Every new method is public surface forever; offer extra operations (e.g. a `Get` the spec models badly) instead of adding them.

## Conventions

- **Validation before I/O**: reject empty IDs/required fields with `&client.ValidationError{Field: "<api_field_name>", Message: utils.CannotBeEmpty}` before making the request. Use the **API's field name** (`requester_vpc_id`, not `RequesterVpcID`), because the message reaches end users who wrote HCL (or, in CLI v2, flags) with that name. Some older code (`dbaas`, `network`) uses `fmt.Errorf("... cannot be empty")`; prefer `ValidationError`, which callers can detect with `errors.As`. Don't replicate server-side business rules (uniqueness, quota, state).
- **Query params**: build `url.Values` and only set a param when the option is non-nil. Follow the API's own names: `_limit`/`_offset`/`_sort` (v0 style) or `page`/`items_per_page`/`sort` (newer v1 endpoints, e.g. `network` v1). Don't silently translate one style into the other.
- **Pagination**: `List(ctx, ListOptions{...})` returns one page; `ListAll(ctx, FilterOptions{...})` loops pages and its options type has no paging fields. Stop on `meta.page.total` when the API returns it (`vpcsRoutesService.ListAll`), otherwise when a page returns fewer items than the limit. Reuse an existing response shape — `helpers.PaginatedResponse[T]`, or the one already used in the package — instead of creating a new one.
- **Per-call headers** (e.g. `x-zone`, API version): `newRequest` + set header + `mgc_http.Do` (see `network/vpcs.go` `CreatePort`, `compute` `x-api-version`). Don't add a global config field for a single call's header.
- **File order** inside `<resource>.go`: enums/constants → `type (...)` DTO block → `XService` interface (doc comment per method) → private struct → methods in interface order.
- **Paths**: use `fmt.Sprintf("/v1/things/%s", id)`; the version (`v0`, `v1`, ...) is part of the path, not the base path.
- **Timestamps**: `time.Time` for RFC 3339; `utils.LocalDateTimeWithoutZone` when the API returns timestamps without a zone.
- **Enums**: typed string constants (`type TagKind string`), and tolerate unknown values when decoding.
- **Docs**: every exported identifier gets a Go doc comment starting with its name (ReadTheDocs is generated from them). Keep comments short; development findings ("the spec says X but the API does Y") go in the PR description, not in code comments.
- **GET requests never send a body** (`NewRequest` drops it, RFC 9110).
- Product code must only import `client`, `helpers`, `internal/...` and the standard library.

## Global services (important)

`sshkeys`, `availabilityzones`, `iam` and `tag` talk to `https://api.magalu.cloud` (no region). **Do not mutate the shared config**: `core.GetConfig()` returns a pointer to the config that every product client built from the same core shares.

- Correct pattern (`tag/client.go`): store the base URL on the product client and apply it to a *copy* of the config inside `newRequest`.
- Known issue: `sshkeys.New`, `availabilityzones.New` and `iam.New` currently do `GetConfig().BaseURL = client.Global`, which silently switches every other client sharing that core (e.g. `compute`) to the region-less URL. New code must follow the `tag` pattern; fixing the three packages is tracked as a bug.

## Testing

- Unit tests only; no test touches the real API. Mock with `httptest.NewServer` and build the client with `client.NewMgcClient(client.WithAPIKey("test"), client.WithBaseURL(client.MgcUrl(server.URL)))`. Put a `test<X>Client(baseURL string) <X>Service` helper at the end of the test file.
- Write the test first and watch it fail; name cases in domain language (`"description is optional"`), not HTTP jargon.
- Assert method, path (including base path, e.g. `/tags/v0/tags`), query string, headers and request body; then the decoded result. On create/update, **assert the body sent** — it is what proves the JSON tags are right.
- There is no testify: each package defines `assertEqual`/`assertError`/`assertNoError`. `assertEqual` compares with `!=`, so passing a map or slice **panics** inside the `httptest` handler. Compare bodies by normalizing both sides to canonical JSON (`json.Unmarshal` → `json.Marshal`) and comparing strings.
- Cover per method: success, empty result, validation error (no request sent), HTTP error (4xx returns `*client.HTTPError`), invalid/`null` body.
- For CallOptions-aware services add the method to the package's `call_scope_test.go` so `X-Project-Id` propagation is verified.
- 5xx tests trigger retries with real backoff — keep `client.WithRetryConfig(1, ...)` or small intervals to keep the suite fast.
- Prefer table-driven tests and `t.Parallel()`. Coverage is reported to SonarCloud; keep new code at the package's current level (most packages are 90–100%).
- `objectstorage` is tested through the `minio_interface.go` abstraction (`mock_minio_test.go`), not HTTP.

## Security and hygiene

- Never commit tokens, keys or `.env` files (`.env` is git-ignored). Examples read `MGC_API_TOKEN`, `MGC_OBJECT_STORAGE_ACCESS_KEY`, `MGC_OBJECT_STORAGE_SECRET_KEY` from the environment.
- Do not log secrets; `NewRequest` logs the API key as `redacted` — keep it that way.
- Don't leave scratch `main.go` files at the repository root: they become part of the root package and get compiled by `go vet ./...`.

## Pull requests

- Branch from `main` (`feat/<product>-<thing>`, `fix/...`), Conventional Commit titles (`feat: add vpc routes`, `fix: ...`) as in `git log`.
- Fill `.github/pull_request_template.md`: what changed, how it was tested, link to the API spec/endpoint docs. Include four short blocks: spec findings (and the sibling used for comparison), new public symbols, deliberate deviations from the spec, what was left out of scope.
- Say explicitly whether the PR has a **breaking change** (even if the answer is "none").
- CI must be green: gofmt, go vet, `go test -race`, SonarCloud quality gate.
