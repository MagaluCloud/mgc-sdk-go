# MGC Go SDK

[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=MagaluCloud_mgc-sdk-go&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=MagaluCloud_mgc-sdk-go)
[![Bugs](https://sonarcloud.io/api/project_badges/measure?project=MagaluCloud_mgc-sdk-go&metric=bugs)](https://sonarcloud.io/summary/new_code?id=MagaluCloud_mgc-sdk-go)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=MagaluCloud_mgc-sdk-go&metric=coverage)](https://sonarcloud.io/summary/new_code?id=MagaluCloud_mgc-sdk-go)
[![CodeQL](https://github.com/MagaluCloud/mgc-sdk-go/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/MagaluCloud/mgc-sdk-go/actions/workflows/github-code-scanning/codeql)
[![Unit Tests](https://github.com/MagaluCloud/mgc-sdk-go/actions/workflows/unit-tests.yml/badge.svg?branch=main&event=push)](https://github.com/MagaluCloud/mgc-sdk-go/actions/workflows/unit-tests.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/MagaluCloud/mgc-sdk-go)](https://goreportcard.com/report/github.com/MagaluCloud/mgc-sdk-go)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/MagaluCloud/mgc-sdk-go)](https://pkg.go.dev/github.com/MagaluCloud/mgc-sdk-go)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

The official Go SDK for [Magalu Cloud](https://magalu.cloud/). It is the foundation of the Magalu Cloud Terraform provider and of the upcoming MGC CLI v2, and the recommended way to call Magalu Cloud APIs from Go.

- Documentation: [docs.magalu.cloud](https://docs.magalu.cloud/)
- API reference for this SDK: [pkg.go.dev](https://pkg.go.dev/github.com/MagaluCloud/mgc-sdk-go)
- Runnable examples: [`cmd/examples`](cmd/examples)

The project is actively developed; new products and endpoints are added regularly. Want your product here? See [Contributing](#contributing).

## Installation

```bash
go get github.com/MagaluCloud/mgc-sdk-go
```

Requires the Go version declared in [`go.mod`](go.mod).

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/MagaluCloud/mgc-sdk-go/client"
	"github.com/MagaluCloud/mgc-sdk-go/compute"
	"github.com/MagaluCloud/mgc-sdk-go/helpers"
)

func main() {
	core := client.NewMgcClient(
		client.WithAPIKey(os.Getenv("MGC_API_TOKEN")),
		client.WithBaseURL(client.BrSe1),
	)

	vms := compute.New(core)

	resp, err := vms.Instances().List(context.Background(), client.CallOptions{}, compute.ListOptions{
		Limit: helpers.IntPtr(10),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, vm := range resp.Instances {
		fmt.Println(vm.ID, vm.Status)
	}
}
```

The pattern is the same for every product: build **one** core client, then create a product client with `<product>.New(core)` and call its services (`Instances()`, `Volumes()`, `Clusters()`...).

## Supported products

| Product | Package | Services |
|---|---|---|
| Audit | [`audit`](audit) | Events, EventTypes |
| Availability Zones *(global)* | [`availabilityzones`](availabilityzones) | AvailabilityZones |
| Block Storage | [`blockstorage`](blockstorage) | Volumes, Snapshots, VolumeTypes, Schedulers |
| Compute (Virtual Machines) | [`compute`](compute) | Instances, InstanceTypes, Images (public and custom), Snapshots |
| Container Registry | [`containerregistry`](containerregistry) | Registries, Repositories, Images, Credentials, ProxyCaches, Users, Members, Scans |
| Database as a Service | [`dbaas`](dbaas) | Instances, InstanceTypes, Engines, Replicas, Clusters, Parameters, ParametersGroup |
| Identity and Access Management *(global)* | [`iam`](iam) | Members, Roles, Permissions, AccessControl, ServiceAccounts, Scopes |
| Kubernetes | [`kubernetes`](kubernetes) | Clusters, Nodepools, Flavors, Versions |
| Load Balancer | [`lbaas`](lbaas) | NetworkLoadBalancers, NetworkListeners, NetworkBackends, NetworkBackendTargets, NetworkHealthChecks, NetworkCertificates, NetworkACLs |
| Network | [`network`](network) | VPCs, Subnets, SubnetPools, Ports, SecurityGroups, Rules, PublicIPs, NatGateways, VpcsRoutes, VpcsPeerings |
| Object Storage | [`objectstorage`](objectstorage) | Buckets, Objects |
| SSH Keys *(global)* | [`sshkeys`](sshkeys) | Keys |
| Tags *(global)* | [`tag`](tag) | Tags, Values, ResourceTypes, Resources |

## Authentication

Use an API key ([how to create one](https://docs.magalu.cloud/docs/devops-tools/api-keys/overview)):

```go
core := client.NewMgcClient(client.WithAPIKey(os.Getenv("MGC_API_TOKEN")))
```

Or a JWT access token (the `Bearer ` prefix is added when missing):

```go
core := client.NewMgcClient(client.WithJWToken(accessToken))
```

Never hard-code credentials; read them from the environment or a secret manager.

## Regions

Regional products use the region set on the core client. The default is `client.BrSe1`.

| Constant | Region |
|---|---|
| `client.BrSe1` | Brazil Southeast 1 (default) |
| `client.BrNe1` | Brazil Northeast 1 |

```go
core := client.NewMgcClient(
	client.WithAPIKey(apiToken),
	client.WithBaseURL(client.BrNe1),
)
```

To work with two regions at the same time, create one core client per region.

### Global products

SSH Keys, Availability Zones, IAM and Tags are global and always call `https://api.magalu.cloud`, whatever region the core client uses. Each accepts a `WithGlobalBasePath` option to override that endpoint.

> **Known issue:** `sshkeys.New`, `availabilityzones.New` and `iam.New` currently overwrite the base URL of the core client they receive, which also affects regional clients created from the same core. Until this is fixed, build these three from a dedicated core client:
>
> ```go
> regional := client.NewMgcClient(client.WithAPIKey(apiToken), client.WithBaseURL(client.BrNe1))
> global := client.NewMgcClient(client.WithAPIKey(apiToken))
>
> vms := compute.New(regional)
> keys := sshkeys.New(global)
> ```
>
> `tag.New` is not affected.

## Projects (`CallOptions`)

Some services accept a `client.CallOptions` right after the context. Set `ProjectID` to run the call in a specific project (sent as the `X-Project-Id` header); pass `client.CallOptions{}` to use the default.

```go
opts := client.CallOptions{ProjectID: "550e8400-e29b-41d4-a716-446655440000"}

volumes, err := blockstorage.New(core).Volumes().ListAll(ctx, opts, blockstorage.VolumeFilterOptions{})
```

Currently supported in `blockstorage`, `compute` (instances, snapshots, custom images) and `kubernetes` (clusters, nodepools).

## Client options

```go
core := client.NewMgcClient(
	client.WithAPIKey(apiToken),
	client.WithBaseURL(client.BrSe1),
	client.WithTimeout(5*time.Minute),
	client.WithUserAgent("my-app/1.0"),
	client.WithLogger(slog.Default().With("service", "mgc")),
	client.WithRetryConfig(3, 1*time.Second, 30*time.Second, 2.0),
	client.WithCustomHeader("X-My-Header", "value"),
)
```

| Option | Default | Description |
|---|---|---|
| `WithAPIKey` / `WithJWToken` | — | Credentials |
| `WithBaseURL` | `client.BrSe1` | Region or custom endpoint |
| `WithTimeout` | 15 min | Timeout per call, including retries |
| `WithRetryConfig` | 3 attempts, 1s → 30s, ×2 | Retries on network errors, HTTP 5xx and 429 |
| `WithLogger` | `slog.Default()` | Structured logger |
| `WithHTTPClient` | `http.DefaultClient` | Custom transport, proxy, TLS |
| `WithUserAgent` | `mgc-sdk-go` | `User-Agent` header |
| `WithCustomHeader` | — | Extra header on every request |

## Pagination

Most list operations come in two forms:

- `List(ctx, ListOptions{Limit, Offset, ...})` returns a single page.
- `ListAll(ctx, FilterOptions{...})` walks every page and returns one slice. Its options have filters only, no `Limit`/`Offset`.

```go
images, err := compute.New(core).Images().ListAll(ctx, compute.ImageFilterOptions{})
```

Use `List` for very large result sets or when you control paging; use `ListAll` for scripts and small or medium collections.

## Request IDs

Put a UUIDv4 in the context to send it as `X-Request-ID` and correlate logs with Magalu Cloud support:

```go
ctx := context.WithValue(context.Background(), client.RequestIDKey, uuid.New().String())
```

## Error handling

```go
err := vms.Instances().Delete(ctx, client.CallOptions{}, id, false)

var httpErr *client.HTTPError
var validationErr *client.ValidationError
var retryErr *client.RetryError

switch {
case errors.As(err, &validationErr):
	// Invalid input, rejected before any request was sent.
	log.Printf("invalid %s: %s", validationErr.Field, validationErr.Message)
case errors.As(err, &httpErr):
	// The API answered with a 4xx status (or a 5xx when retries are disabled).
	log.Printf("HTTP %d: %s", httpErr.StatusCode, httpErr.Body)
case errors.As(err, &retryErr):
	// Every attempt failed (network error, 5xx or 429). LastError holds the last failure.
	log.Printf("gave up after %d attempts: %v", retryErr.Retries, retryErr.LastError)
case err != nil:
	// Context canceled, timeout, decoding error...
	log.Print(err)
}
```

## Object Storage

Object Storage is S3-compatible and uses separate access keys:

```go
store, err := objectstorage.New(core,
	os.Getenv("MGC_OBJECT_STORAGE_ACCESS_KEY"),
	os.Getenv("MGC_OBJECT_STORAGE_SECRET_KEY"),
	objectstorage.WithEndpoint(objectstorage.BrNe1), // default: objectstorage.BrSe1
)

err = store.Buckets().Create(ctx, "my-bucket")
err = store.Objects().Upload(ctx, "my-bucket", "hello.txt", []byte("hello"), "text/plain", nil)
data, err := store.Objects().Download(ctx, "my-bucket", "hello.txt", nil)
url, err := store.Objects().GetPresignedURL(ctx, "my-bucket", "hello.txt", objectstorage.GetPresignedURLOptions{})
```

Buckets also support policies, CORS, versioning and object lock; objects support streaming upload/download, directory upload/download, copy, versions, metadata and lock. See [`cmd/examples/objectstorage`](cmd/examples/objectstorage).

## Examples

Each product has a runnable example in [`cmd/examples`](cmd/examples):

```bash
export MGC_API_TOKEN=...
go run ./cmd/examples/compute
```

> Examples create and delete real resources and may incur costs.

## Development

```bash
go build ./...
gofmt -l .           # must print nothing
go vet ./...
go test -race ./...
```

The `Makefile` has shortcuts (`make test`, `make test-race`, `make test-coverage`, `make go-fmt`, `make go-vet`). Coding agents should read [AGENTS.md](AGENTS.md) first.

## Contributing

Magalu Cloud teams and the community are welcome to add products and features. The short version:

1. Open an issue (or talk to `@MagaluCloud/terraform-cli-devs`) describing the product or endpoint, with a link to its API spec.
2. Create a branch from `main` and follow the existing package layout; `tag/` and `blockstorage/` are good references.
3. Add unit tests (`httptest`, no real API calls), an example under `cmd/examples/<product>`, and update the **Supported products** table.
4. Make sure `gofmt`, `go vet` and `go test -race ./...` pass, then open a PR using the template.

The full step-by-step guide is in [CONTRIBUTING.md](CONTRIBUTING.md), and the technical conventions are in [AGENTS.md](AGENTS.md).

## License

Apache 2.0. See [LICENSE](LICENSE).
