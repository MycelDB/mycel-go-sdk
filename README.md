# Mycel Go SDK

[![CI](https://github.com/MycelDB/mycel-go-sdk/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/MycelDB/mycel-go-sdk/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/myceldb/mycel-go-sdk.svg)](https://pkg.go.dev/github.com/myceldb/mycel-go-sdk)
[![License](https://img.shields.io/github/license/MycelDB/mycel-go-sdk)](LICENSE)

Go connector for MycelDB daemon APIs.

Module path:

```text
github.com/myceldb/mycel-go-sdk
```

The SDK generates Go protobuf/gRPC stubs from the language-independent `mycel-api` protobuf contracts and provides:

- daemon dial helpers
- plaintext/TLS/mTLS transport config
- user login, refresh, and logout helpers
- operator/admin login, refresh, and logout helpers
- automatic access-token refresh with one retry on expired-token `Unauthenticated`
- bearer-token metadata injection
- generated Admin and Client service clients under `gen/go/` after generation, including lexical Search and admin lexical maintenance clients
- call timeout helpers
- session/transaction helpers, including opaque revision-fenced commits
- thin graph/query convenience methods
- structured query builders and explain helpers for common indexed/text/semantic/path/aggregate shapes
- graph-change watch helpers
- authoritative embedding-set and derived-data helpers with exact Float32 bytes, replay-safe bounded uploads, validated export streams, opaque publication/source evidence, and repeated-token/cursor rejection
- exact vector retrieval helpers with independent freshness/coverage/accuracy/partial policies, caller-lowered budgets, managed natural-language query embeddings, request-preserving opaque pagination, structured typed failures, and index/retrieval-maintenance operation helpers
- Admin repository-backed deployment backup helpers for repository catalog, backup operations, backup-set validation/deletion, retention, observability, and restore planning/operations
- Admin usage-accounting helpers for read-only space/domain usage snapshots, accounting health, hard usage limit CRUD, and stable usage-admission error reasons

Generated code is committed under `gen/go/` so tagged Go module releases are self-contained.

## Compatibility

Use a daemon line listed as supported for the SDK version below. A successful gRPC connection or health check does not prove that an RPC's protobuf wire contract is compatible.

| Go SDK line | Generated API line | Supported daemon line | Notes |
| --- | --- | --- | --- |
| `v0.20.x` | `v0.20` | `v0.20.x` | Do not use for Mycel v0.21 semantic Admin RPCs. Its string-valued semantic trigger field is wire-incompatible with the v0.21 enum field. |
| `v0.21.x` | `v0.21` | `v0.21.x` | Required for channel-owned Search queries and enum-only semantic trigger events. Older daemon lines are not certified. |
| `v0.22.x` | `v0.22` | `v0.22.x` | Required for graph automation reconciliation and revision-fenced graph-write helpers. |
| `v0.23.x` | `v0.23` | `v0.23.x` | Required for semantic projection consistency policies and per-channel freshness diagnostics. |
| `v0.24.x` | `v0.24` | `v0.24.x` | Required for production backup/restore operations, backup observability, restored-derived readiness, usage accounting, and usage admission helpers. |
| `v0.25.x` | `v0.25` | `v0.25.x` | Repository-backed backup sets are the only public backup model; local backup helpers and cluster-specific backup helper names were removed. |
| `v0.26.x` | `v0.26` | `v0.25.x`, `v0.26.x` | The wire contract is unchanged. The existing usage helpers can read `graph.logical_bytes` from a daemon that supports the metric. |

Install the current SDK with `go get github.com/myceldb/mycel-go-sdk@v0.26.0`.

Machine-readable compatibility metadata is published at [`.release/mycel-compatibility.json`](.release/mycel-compatibility.json). Deployment tooling must fail closed for missing or unknown metadata/schema versions, unknown daemon lines, or contradictory compatibility declarations.

### Migrating semantic trigger events to v0.21

Mycel API v0.21 replaced free-form trigger strings with `SemanticTriggerEventType`. Legacy v0.20 code such as `Events: []string{"node.created"}` must not be used with a v0.21 daemon. Use generated enum constants instead:

```go
import adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"

trigger := &adminv1.SemanticTriggerPolicy{
    Events: []adminv1.SemanticTriggerEventType{
        adminv1.SemanticTriggerEventType_SEMANTIC_TRIGGER_EVENT_TYPE_NODE_CREATED,
        adminv1.SemanticTriggerEventType_SEMANTIC_TRIGGER_EVENT_TYPE_NODE_UPDATED,
        adminv1.SemanticTriggerEventType_SEMANTIC_TRIGGER_EVENT_TYPE_EDGE_CREATED,
        adminv1.SemanticTriggerEventType_SEMANTIC_TRIGGER_EVENT_TYPE_EDGE_DELETED,
    },
    Labels:   []string{"Note"},
    Debounce: "30s",
}
```

Supported explicit values are:

- `SEMANTIC_TRIGGER_EVENT_TYPE_CHANGED`
- `SEMANTIC_TRIGGER_EVENT_TYPE_NODE_CREATED`
- `SEMANTIC_TRIGGER_EVENT_TYPE_NODE_UPDATED`
- `SEMANTIC_TRIGGER_EVENT_TYPE_NODE_DELETED`
- `SEMANTIC_TRIGGER_EVENT_TYPE_EDGE_CHANGED`
- `SEMANTIC_TRIGGER_EVENT_TYPE_EDGE_CREATED`
- `SEMANTIC_TRIGGER_EVENT_TYPE_EDGE_UPDATED`
- `SEMANTIC_TRIGGER_EVENT_TYPE_EDGE_DELETED`

`SEMANTIC_TRIGGER_EVENT_TYPE_UNSPECIFIED` and unknown numeric values are invalid. An empty event set asks the daemon to apply its documented `CHANGED` default.

### Read-only daemon compatibility check

The focused daemon test validates an in-memory typed v0.21 rule against an existing authorized space/domain and verifies that the wire-equivalent legacy value `110` is rejected. It performs no semantic-rule mutation:

```sh
MYCEL_V021_COMPAT_SPACE_ID=<space-uuid> \
MYCEL_V021_COMPAT_DOMAIN_ID=<domain-uuid> \
MYCELD_GRPC_ADDR=127.0.0.1:9091 \
MYCEL_ACCESS_TOKEN=<operator-token> \
go test -run TestV021SemanticTriggerCompatibilityAgainstDaemon ./...
```

The space/domain must already exist in a disposable or approved test environment, and the supplied operator must have semantic-management authority for that scope. Do not run this check against shared staging unless separately approved.

## Generate protobuf stubs

The committed stubs on release branches are generated from the matching `mycel-api` release tag. The current development line is aligned with `mycel-api` `v0.26.0`.

By default generation reads protobufs from a sibling checkout:

```text
../mycel-api/api/proto
```

For release-aligned regeneration, check out `mycel-api` at the matching release tag, then run:

```sh
make generate
```

Or set a custom API checkout path:

```sh
MYCEL_API_ROOT=/path/to/mycel-api make generate
```

Generated files are written to `gen/go/` and should be committed when API contracts change.

## Vector retrieval and index maintenance

Retrieval helpers validate typed Float32 bytes, support `EXACT`, `APPROXIMATE`,
and `AUTO` accuracy, keep requested accuracy distinct from daemon-reported
achieved accuracy, keep freshness/coverage/partial-result choices independent,
reject budgets above the accepted hard ceilings, and never expose a client
fingerprint channel. `RetrievalPager` sends natural-language
query text only on the first request and uses only the opaque continuation on
later pages:

```go
request, err := mycel.NewNaturalLanguageRetrievalRequest(
    mycel.VectorRetrievalOptions{
        Scope: &commonv1.ResourceScope{SpaceId: spaceID, DomainId: domainID},
        Population: mycel.VectorPopulationOptions{
            EmbeddingDefinitionVersionIDs: []string{definitionVersionID},
        },
        Limit: 100, PageSize: 25, RetrievalRequestID: requestID,
        Policy: mycel.RetrievalPolicyOptions{
            Coverage: commonv1.IndexCoveragePolicy_INDEX_COVERAGE_POLICY_SNAPSHOT_COMPLETE,
        },
    },
    queryText, definitionVersionID, profileVersionID,
)
if err != nil { panic(err) }
pager, err := client.NewRetrievalPager(request)
if err != nil { panic(err) }
for !pager.Done() {
    page, err := pager.Next(ctx)
    if err != nil { panic(err) }
    _ = page.GetResults()
}
```

Phase 10 adds immutable Search Profile lifecycle, execution, composed retrieval,
and explanation support. Runtime parameter values are cloned and sent only on
the first profile page; continuations carry only the opaque token plus pinned
profile identity:

```go
limits, err := (mycel.RetrievalExecutionLimitOptions{
    MaximumCandidatesExamined: proto.Uint64(10_000),
}).Proto()
if err != nil { panic(err) }
request, err := mycel.NewSearchProfileRequest(mycel.SearchProfileExecutionOptions{
    Scope: &commonv1.ResourceScope{SpaceId: spaceID, DomainId: domainID},
    SearchProfileID: profileID,
    SearchProfileVersionID: profileVersionID, // optional: omit to pin active
    Parameters: mycel.SearchProfileParameters{
        "query": mycel.SearchProfileTextParameter(queryText),
    },
    RetrievalRequestID: requestID,
    PageSize: 25,
    ExecutionLimits: limits,
})
if err != nil { panic(err) }
pager, err := client.NewSearchProfilePager(request)
if err != nil { panic(err) }
for !pager.Done() {
    page, err := pager.Next(ctx)
    if err != nil { panic(err) }
    _ = page.GetResults()
}
```

`NewComposedRetrievalRequest` validates exact/AUTO production policy, path and
fusion identities, finite positive weights, bounded limits, and the default RRF
constant (`k=60`). `SearchProfileGQLClause` builds the structural GQL clause
while runtime values remain in `QueryParameters`. `AdminClient.SearchProfiles`, pagination helpers, and
`ValidateAndActivateSearchProfileVersion` expose immutable catalog lifecycle
operations while preserving ETag and validation-plan evidence.

Phase 7 added lexical configuration builders. They validate stable
projection/field identities, analyzer-version bindings, BM25/BM25F settings,
and structured TERM/AND/OR/NOT/PHRASE/FIELD/KEYWORD expressions. Phase 8
generated bindings now include the typed lexical retrieval branch and lexical
coverage-budget fields; high-level lexical execute helpers remain intentionally
deferred until the daemon serving path is qualified:

```go
membership, err := mycel.NewLexicalIndexMembership(
    mycel.LexicalDocumentProjectionOptions{
        ProjectionID: projectionID,
        EntityKind: commonv1.EntityKind_ENTITY_KIND_NODE,
        Fields: []mycel.LexicalFieldConfigurationOptions{{
            LexicalFieldID: fieldID, SourceFieldID: sourceFieldID,
            IndexAnalyzerVersionID: analyzerVersionID,
            SearchAnalyzerVersionID: analyzerVersionID,
            EmitPositions: true,
        }},
    },
)
if err != nil { panic(err) }
configuration, err := (mycel.LexicalIndexConfigurationOptions{
    DefaultRanking: mycel.LexicalRankingOptions{Algorithm: mycel.LexicalRankingBM25},
}).Proto()
if err != nil { panic(err) }
term, err := mycel.LexicalTerm("graph memory")
if err != nil { panic(err) }
_ = membership
_ = configuration
_ = term
```

`AdminClient` exposes generated index and retrieval-maintenance clients plus
list-all pagination, etag-safe lifecycle helpers, inspect/validate/rebuild/
compaction/managed-generation/backfill/reconciliation helpers, retry/get,
reconnectable maintenance operation watching, and cancellation.

Phase 11 adds retrieval-storage inspection, digest-bound planning and explicit
confirmation-gated apply helpers. Apply copies daemon-issued plan evidence and
requires caller-provided idempotency, backup identity and external-data
acknowledgement whenever the typed plan requires them:

```go
inspection, err := admin.InspectRetrievalStorage(ctx, scope)
if err != nil { panic(err) }
plan, err := admin.PlanRetrievalStorageAction(ctx, inspection,
    adminv1.RetrievalStorageAction_RETRIEVAL_STORAGE_ACTION_VALIDATE)
if err != nil { panic(err) }
operation, err := admin.ApplyRetrievalStorageAction(ctx, plan,
    mycel.RetrievalStorageApplyOptions{IdempotencyKey: requestID})
if err != nil { panic(err) }
_ = operation
```

`ParseStructuredError` preserves unknown reasons, retry disposition, and typed
retrieval, limit and inference details without parsing human-readable messages;
`StorageCompatibilityDetail` extracts bounded Phase 11 storage evidence.
Revision and limit evidence is exposed as decimal strings to remain lossless
across JSON and JavaScript boundaries.

## Test

```sh
make test
```

`make test` runs generation first, then `go test ./...`.

## Usage

```go
package main

import (
    "context"

    mycel "github.com/myceldb/mycel-go-sdk"
    clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
)

func main() {
    ctx := context.Background()
    client, err := mycel.Dial(ctx, mycel.Config{
        Addr:     "127.0.0.1:9091",
        Username: "alice",
        Password: "secret",
    })
    if err != nil {
        panic(err)
    }
    defer client.Close()

    _, err = client.Space.ListSpaces(client.AuthContext(ctx), &clientv1.ListSpacesRequest{})
    if err != nil {
        panic(err)
    }
}
```

Admin APIs use `DialAdmin`:

```go
admin, err := mycel.DialAdmin(ctx, mycel.Config{
    Addr:     "127.0.0.1:9091",
    Username: "operator",
    Password: "secret",
})
```

`Dial` and `DialAdmin` store access-token expiry and refresh tokens returned by login. Before protected RPCs, the SDK refreshes near-expiry tokens automatically. If a protected unary RPC or stream setup fails with `Unauthenticated` because the access token is expired, the SDK refreshes once and retries once. You can also call `Refresh`, `Logout`, or `GetMyAccess` directly on client or admin handles.

Long-running services that cache delegated user clients created with `AdminClient.DialUserClient` should evict and re-mint the cached client when `mycel.IsAuthSessionInvalid(err)` returns true. That predicate recognizes Mycel auth-session `ErrorInfo` reasons such as `auth_session_revoked`, `auth_session_expired`, `auth_session_invalid`, and `refresh_session_invalid`; it does not classify true authorization failures (`PermissionDenied`) or missing graph resources.

Transaction operation IDs can be generated client-side and passed when beginning a transaction. They are correlation metadata only, not idempotency keys:

```go
operationID := mycel.NewOperationID()
tx, err := client.BeginReadWriteTransactionWithOperationID(ctx, sessionID, operationID)
if err != nil {
    panic(err)
}
// Perform graph writes against tx.GetTransactionId().
commit, err := client.CommitTransactionResult(ctx, tx.GetTransactionId())
if err != nil {
    panic(err)
}
_ = commit.GetOperationId() // matches operationID
```

For an ambiguous read-write commit outcome, use a durable idempotency key and
retry with the same key, space, domain, and canonical graph mutation:

```go
const commitKey = "import-batch-2026-10-19-0001" // persist before the first attempt
tx, err := client.BeginIdempotentReadWriteTransaction(
    ctx, sessionID, spaceID, domainID, commitKey,
)
if err != nil {
    panic(err)
}
// Stage graph writes against tx.Transaction.GetTransactionId().
result, err := client.CommitIdempotentTransactionWithRetry(
    ctx,
    tx,
    mycel.IdempotentCommitRetryPolicy{MaxAttempts: 3},
)
if err != nil {
    // The helper retries only ambiguous transport/server outcomes and keeps
    // the exact transaction ID, scope, and key. Explicit conflicts, capacity
    // failures, and validation errors return immediately.
    panic(err)
}
if result.GetIdempotentReplay() {
    // result.Commit is the original durable commit, not a new commit.
}
```

Keys are scoped to the authenticated principal, space, and domain, are limited
to 128 UTF-8 bytes, and are retained by the daemon for 30 days. Reusing a key
for a different canonical mutation fails rather than executing it. A stable
node or edge ID is sufficient when retrying one idempotent upsert and duplicate
entity creation is the only risk. Use transaction-level idempotency for grouped
writes, non-upsert mutations, or any commit whose outcome can be lost after the
server has durably applied it. `operation_id` remains correlation metadata and
must not be used as an idempotency key.

Common structured query shapes can be built without hand-assembling every protobuf field:

```go
query, err := mycel.IndexedNodeLookupQuery("n", "Note", "title", "Roadmap", "note")
if err != nil {
    panic(err)
}
diag, err := client.ExplainQuery(ctx, txID, query)
if err != nil {
    panic(err)
}
_ = diag.GetPlan()
res, err := client.ExecuteQuery(ctx, txID, query, 50)
if err != nil {
    panic(err)
}
_ = res.GetResult().GetRows()
```

Other helpers include `OrderedNodeQuery`, `TextPredicateQuery`, `PathQuery`, `AggregateCountQuery`, `AggregatePropertyQuery`, and `ExplainGQL`.

Ranked lexical and exact-vector retrieval use typed GQL parameters. Query text and `TOP` are values, while index and optional immutable version IDs remain structural:

```go
queryText := mycel.QueryTextParameter("raft recovery")
top, err := mycel.QueryParameter(uint64(25))
if err != nil {
    panic(err)
}
maximumCandidates := uint64(1000)
limits, err := (mycel.QueryResourceLimitOptions{MaximumCandidatesExamined: &maximumCandidates}).Proto()
if err != nil {
    panic(err)
}
response, err := client.ExecuteGQLWithOptions(ctx, txID,
    `MATCH (n:Article) SEARCH n USING LEXICAL INDEX 'articles' QUERY TEXT $query TOP $top AS hit RETURN n, SCORE(hit), RANK(hit), EVIDENCE(hit)`,
    mycel.ExecuteGQLOptions{Parameters: mycel.QueryParameters{"query": queryText, "top": top}, PageSize: 25, ResourceLimits: limits},
)
if err != nil {
    panic(err)
}
_ = response.GetDiagnostics().GetPlanCacheStatistics()
```

Use `QueryVectorParameter` or `QueryVectorBytesParameter` for canonical typed vectors. `ParseStructuredError` exposes stable resource-exhaustion reasons and limit evidence.

Direct semantic search supports typed hard-eligibility filters and opaque continuation tokens from Mycel API/daemon v0.21.0 or later:

```go
published, err := mycel.SemanticEqual("status", "published")
if err != nil {
    panic(err)
}
request := &clientv1.SemanticSearchRequest{
    SpaceId: spaceID,
    DomainId: domainID,
    Query: "raft recovery",
    Limit: 25,
    Filter: mycel.NewSemanticEligibilityFilter(
        []string{"Article"},
        nil,
        published,
        mycel.SemanticMissing("deleted_at"),
    ),
}
page, err := client.SemanticSearch(ctx, request)
if err != nil {
    panic(err)
}
if token := page.GetNextPageToken(); token != "" {
    request.PageToken = &token
    nextPage, err := client.SemanticSearch(ctx, request)
    if err != nil {
        panic(err)
    }
    _ = nextPage
}
```

Continuation tokens are request- and visibility-bound. Keep them opaque, preserve every result-affecting request field, and surface stale or mismatched-token errors instead of silently restarting pagination. `SemanticEqual("property", nil)` means explicit protobuf null; use `SemanticMissing("property")` for an absent key.

Graph changes can be watched with `GraphChangeService.WatchGraphChanges` through the SDK helper. Persist the last processed `event.revision` and use it as `after_revision` when reconnecting:

```go
var lastRevision int64 // load from durable client checkpoint storage
watchCtx, stopWatch := context.WithCancel(ctx)
defer stopWatch()
stream, err := client.WatchGraphChanges(watchCtx, &clientv1.WatchGraphChangesRequest{
    SpaceId:        spaceID,
    DomainId:       domainID,
    AfterRevision:  &lastRevision,
    IncludeCurrent: true,
})
if err != nil {
    panic(err)
}
for {
    msg, err := stream.Recv()
    if err != nil {
        break // reconnect later with the last persisted revision
    }
    switch payload := msg.GetMessage().(type) {
    case *clientv1.WatchGraphChangesResponse_Event:
        event := payload.Event
        if event.GetOrigin().GetOperationId() == operationID {
            continue // optional: ignore a write issued by this workflow
        }
        // Apply event to local cache or derived state.
        lastRevision = event.GetRevision()
        // Persist lastRevision after successful processing.
    case *clientv1.WatchGraphChangesResponse_Gap:
        // Requested history is unavailable. Rebuild/resync local state, persist
        // a fresh checkpoint, and open a new stream.
        return
    }
}
```

Watch helpers refresh/retry only while opening the stream. They do not automatically reconnect or resume if a long-lived stream ends later. Track the last received `event.revision`, reconnect with `after_revision`, and handle `gap` by invalidating or rebuilding local derived state. If you stop reading early, cancel the parent context. Global `CallTimeout` / `MYCEL_CALL_TIMEOUT` applies to watch streams, so long-lived watchers should usually avoid a short global call timeout.

### Managed catalog and inference helpers

Phase 3 helpers keep etags, authorization revisions, and watch cursors opaque;
preserve list requests while following pagination; and provide typed schema-plan,
resource-lifecycle, capability, and managed credential lifecycle operations. For example,
use `SchemaPlanHandleFromProto(plan).ApplyRequest(key)` rather than constructing
plan fingerprints, `InferenceAttemptWatchCursorFromProto` plus
`ResumeInferenceAttemptWatchRequest` to reconnect, and
`CreateManagedInferenceCredential` / `RotateManagedInferenceCredential` so the
SDK-owned request copy is cleared after the RPC. Rotation,
`SetManagedInferenceCredentialStatus`, and `DeleteManagedInferenceCredential`
fetch current metadata and derive mandatory etag preconditions on every mutation;
caller-supplied preconditions are rejected. Replacement inference endpoint,
model, capability, price-definition, and catalog-version helpers cover root
creation, version creation, activation, and retirement. Version mutations fetch
current roots or versions and reject caller-supplied etag preconditions.
`ListAllEmbeddingDefinitions`,
`ListAllAnalyzers`, and the `ListAllInference*` helpers consume every page without
mutating the caller's request.

### Authoritative embedding sets

`Client.Embedding` and `Client.DerivedData` expose the generated Phase 4 services. Prefer `EncodeEmbeddingFloat32LE` (or the explicitly checked `EncodeEmbeddingFloat64LE` convenience), `PrepareEmbeddingUploadBatches`, `UploadEmbeddingBatches`, `NewFinalizeEmbeddingSetRequest`, and the opaque `EmbeddingSetHandle` / `DerivedSourceSnapshotHandle` request builders. Prepared uploads retain stable batch IDs, SHA-256 content digests, and idempotency keys across retries. `ListAllEmbeddingSets` and `ListAllDerivedDataWork` preserve the caller request and reject repeated page tokens; `OpenEmbeddingSetExport` validates stream order and canonical chunk digests. Opaque revision, publication, source-snapshot, page, and cursor evidence is retained for retransmission but has no SDK construction or parsing API.

Admin backup helpers wrap the repository-backed `mycel.admin.v1.AdminBackupService`. Deployment backup archive formats use `adminv1` from `github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1`:

```go
policy, err := admin.GetBackupPolicy(ctx)
backup, err := admin.StartBackup(ctx, &adminv1.StartBackupRequest{
    RepositoryId:       "repo-prod",
    Reason:             "before upgrade",
    ArchiveFormat:      adminv1.BackupArchiveFormat_BACKUP_ARCHIVE_FORMAT_TAR_ZST,
    CaptureProvider:    adminv1.BackupCaptureProvider_BACKUP_CAPTURE_PROVIDER_FILESYSTEM_IMMUTABLE_COPY,
    QuiesceReadProfile: adminv1.BackupQuiesceReadProfile_BACKUP_QUIESCE_READ_PROFILE_CONTROL_ONLY,
})
operation, err := admin.GetBackupOperation(ctx, backup.GetOperation().GetBackupSetId())
sets, err := admin.ListBackupSets(ctx, "repo-prod", 100, "")
validation, err := admin.ValidateBackupSet(ctx, "repo-prod", "backup-set-...", &adminv1.ValidationOptions{RequireCompleteMarker: true})
observability, err := admin.GetBackupObservability(ctx, &adminv1.GetBackupObservabilityRequest{
    RepositoryId:          "repo-prod",
    IncludeRetentionProbe: true,
})
_ = policy
_ = operation
_ = sets
_ = validation
_ = observability
```

### Migrating backup helpers to v0.25

`v0.25` removes daemon-local backup helpers and cluster-specific backup helper names. Replace `TriggerBackup`, `GetBackupStatus`, `ListBackups`, and `DeleteBackup` with repository-backed `StartBackup`, `GetBackupOperation`, `ListBackupSets`, `ValidateBackupSet`, and `DeleteBackupSet`. Replace `StartClusterBackup`, `GetClusterBackupStatus`, `ListClusterBackupOperations`, `ListClusterBackupSets`, `ValidateClusterBackupSet`, `PlanClusterRestore`, and related restore helpers with their deployment-wide `StartBackup`, `GetBackupOperation`, `ListBackupOperations`, `ListBackupSets`, `ValidateBackupSet`, `PlanRestore`, and restore-operation equivalents.

## Environment config

`ConfigFromEnv` reads:

| Variable | Default | Description |
| --- | --- | --- |
| `MYCELD_GRPC_ADDR` | `127.0.0.1:9091` | MycelDB daemon gRPC address to dial. |
| `MYCEL_USERNAME` | Empty | Username used for SDK login. |
| `MYCEL_PASSWORD` | Empty | Password used for SDK login. |
| `MYCEL_ACCESS_TOKEN` | Empty | Existing bearer access token to use instead of starting unauthenticated. |
| `MYCEL_ACCESS_TOKEN_EXPIRE_TIME` | Zero time | RFC3339 access-token expiry timestamp used to decide when refresh is needed. |
| `MYCEL_REFRESH_TOKEN` | Empty | Refresh token used to renew access tokens. |
| `MYCEL_REFRESH_BEFORE` | `30s` effective default | Go duration before access-token expiry when the SDK should proactively refresh. |
| `MYCEL_CALL_TIMEOUT` | No timeout | Go duration applied as a per-RPC timeout when set. |
| `MYCELD_TLS` | `false` | Enables TLS transport when set to a truthy value. |
| `MYCELD_TLS_CA_FILE` | Empty | Path to a PEM CA bundle used to verify the daemon TLS certificate. |
| `MYCELD_TLS_SERVER_NAME` | Empty | TLS server name override for certificate verification. |
| `MYCELD_TLS_INSECURE_SKIP_VERIFY` | `false` | Skips TLS certificate verification when set to a truthy value; for local/testing use only. |
| `MYCELD_TLS_CLIENT_CERT_FILE` | Empty | Path to the client certificate PEM file for mTLS. |
| `MYCELD_TLS_CLIENT_KEY_FILE` | Empty | Path to the client private key PEM file for mTLS. |
| `MYCEL_CLIENT_NAME` | `mycel-go-sdk` | Client application name sent in login metadata. |
| `MYCEL_CLIENT_VERSION` | Empty | Client application version sent in login metadata. |
| `MYCEL_CLIENT_PLATFORM` | `go` | Client platform identifier sent in login metadata. |
| `MYCEL_CLIENT_DEVICE_LABEL` | Empty | Optional device label sent in login metadata. |

## Contributing

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for SDK contribution guidelines, generated binding policy, and compatibility expectations. See [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) for community standards and [`CHANGELOG.md`](CHANGELOG.md) for release notes.

## Security

Please report suspected vulnerabilities privately through GitHub Security Advisories / private vulnerability reporting. See [`SECURITY.md`](SECURITY.md).

## License

Licensed under the Apache License, Version 2.0. See [`LICENSE`](LICENSE).
