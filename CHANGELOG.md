# Changelog

All notable changes to the Mycel Go SDK should be documented in this file.

This project follows the spirit of [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and uses Go module semantic versioning. Before `v1.0.0`, exported helper APIs may still evolve, but source-incompatible changes should be called out clearly.

## [Unreleased]

## [v0.27.0] - 2026-12-15

### Added

- Added generated clients and helpers for revision-aware schemas and reads, embedding types and definitions, embedding sets, indexes, inference catalogs, profiles, credentials, authorizations, budgets, attempts, Search Profiles, and derived-data operations.
- Added exact lexical, vector, composed, and Search Profile `RetrievalService` request builders with typed policies, explain evidence, graph expansion, and opaque continuation handling.
- Added typed QueryService retrieval clauses, query parameter values, bounded predicate negation, and revision evidence helpers.
- Added retrieval maintenance and retrieval-storage helpers for status, operations, classified inventory, digest-bound plans, daemon confirmation evidence, apply, cancel, and watch flows.
- Added stable structured-error, revision, operation, catalog, retrieval, and managed-inference helper coverage plus the frozen Phase 13 SDK interoperability fixture.

### Changed

- Regenerated committed Go protobuf/gRPC bindings from exact `mycel-api` v0.27.0 release source `d11381b2524e63979a0dacb6bce637327b55d2d9`.
- Domain policy helpers expose discovery, search, and read-only settings; the removed domain semantic-mode shortcut is no longer constructible.
- SDK helpers preserve daemon-provided opaque cursors, digests, confirmation tokens, revisions, and preconditions without synthesizing authority evidence.

### Removed

- Removed direct semantic and legacy search generated clients, helpers, and compatibility fixtures.
- Removed semantic, lexical-maintenance, semantic-maintenance/migration, and intelligence-access Admin clients.

### Compatibility

- This is a coordinated pre-v1 breaking line. Use it with the v0.27 API and daemon and migrate removed Search/Semantic surfaces to `RetrievalService`, Search Profiles, and the replacement managed admin services.
- v0.25 and v0.26 daemon API lines are incompatible with the v0.27 SDK contract.

## [v0.26.0] - 2026-11-26

### Changed

- Regenerated bindings from `mycel-api v0.26.0`, including documentation for the `graph.logical_bytes` usage metric. Existing usage helpers handle it as a string metric name; no new SDK method is required.

### Compatibility

- Protobuf and helper APIs are unchanged from v0.25.0. The SDK retains v0.25 daemon compatibility and targets the v0.26 daemon line. `graph.logical_bytes` is only available from a daemon that supports it and is not hard-limit eligible.

## [v0.25.0] - 2026-11-24

### Added

- Regenerated Go protobuf/gRPC bindings from `mycel-api v0.25.0`, including the repository-only deployment backup contract.
- Added deployment-wide backup helper methods (`StartBackup`, `GetBackupOperation`, `ListBackupOperations`, `ListBackupSets`, `GetBackupSet`, `ValidateBackupSet`, `DeleteBackupSet`, `PlanRestore`, `StartRestore`, `GetRestoreOperation`, `ListRestoreOperations`, and `CancelRestoreOperation`).

### Removed

- Removed daemon-local backup helpers (`TriggerBackup`, `GetBackupStatus`, `ListBackups`, and `DeleteBackup`). Repository-backed backup sets are now the only public durable backup model.
- Removed cluster-specific backup/restore helper names (`StartClusterBackup`, `GetClusterBackupStatus`, `ListClusterBackupOperations`, `ListClusterBackupSets`, `ValidateClusterBackupSet`, `PlanClusterRestore`, and related restore helpers) in favor of deployment-wide v0.25 names.

### Compatibility

- Requires the coordinated Mycel API and daemon v0.25.0 backup contract. v0.25 clients and daemons should be updated together; v0.24 local backup helpers and cluster-specific helper names are source-incompatible with this line.

## [v0.24.0] - 2026-11-23

### Added

- Added AdminClient usage-accounting helper methods and regenerated admin usage bindings for read-only space/domain usage snapshots, batch/list responses, accounting health, and hard usage limit CRUD through `AdminUsageAdmissionService`.
- Added stable usage-admission error helpers for `mycel.usage` `google.rpc.ErrorInfo` reasons (`usage_limit_exceeded`, `usage_write_gate_blocked`).
- Regenerated common access bindings for usage-accounting capability enum values.
- Added an AdminClient helper and regenerated admin backup bindings for backup/restore observability snapshots, metric rows, and alert conditions.
- Regenerated admin cluster bindings for restored-cluster derived subsystem readiness fields.
- Added AdminClient helper methods and regenerated admin backup bindings for repository retention planning/apply RPCs and plan/action evidence messages.
- Regenerated admin backup bindings for per-node restore progress evidence used by Kubernetes restore controller/helper status.
- Regenerated admin backup bindings for the Phase 7 restore execution contract additions, including target node mappings, staging location, clean-target/source-fencing preconditions, and restore progress messages.
- Regenerated admin backup bindings for the repository-backed backup/restore contract foundation, including backup repository CRUD/validation, backup-set catalog, and restore planning/operation messages.
- Regenerated backup-set validation, compatibility, capacity, and manifest summary fields for daemon Phase 4 restore-readiness validators.
- Added AdminClient helper methods for backup repositories, repository-backed backup-set validation/deletion, backup operation listing, and restore planning/operation RPCs.
- Added `IsClusterQuiesced`, `IsTransactionAbortedByQuiesce`, and `BackupQuiesceReason` helpers for stable `mycel.backup` quiesce ErrorInfo handling.

### Compatibility

- Requires the coordinated Mycel API and daemon v0.24.0 contract for production backup/restore, backup observability, restored-derived readiness, usage accounting, and hard usage admission helpers. v0.24 clients and daemons should be updated together.

### Validation

- `go test ./...`, `git diff --check`, and pull-request CI passed for the merged v0.24 SDK contract.

## [v0.23.1] - 2026-11-18

### Added

- Added `IsAuthSessionInvalid` and `AuthSessionInvalidReason` helpers for long-running services to identify stale delegated/auth sessions and evict cached clients.

### Compatibility

- SDK patch release. The public protobuf/API contract and generated v0.23 bindings are unchanged from `v0.23.0`.
- The new helpers recognize stable `mycel.auth` `google.rpc.ErrorInfo` reasons emitted by `mycel v0.23.1` and later for stale delegated/auth sessions.

## [v0.23.0] - 2026-11-17

### Added

- Regenerated Go protobuf/gRPC bindings from `mycel-api v0.23.0`, including semantic projection consistency policies and per-channel search freshness diagnostics.

### Compatibility

- Requires the coordinated Mycel API and daemon v0.23.0 contract for semantic consistency behavior. v0.23 clients and daemons must be updated together; no legacy semantic-search compatibility bridge is provided.

## [v0.22.0] - 2026-11-09

### Added

- Added graph automation reconciliation helpers for durable start, progress reads, and cancellation.
- Added revision-fence helpers for authenticated graph read dependencies.
- Added a prominent SDK/API/daemon compatibility matrix and semantic-trigger enum migration guidance.
- Added versioned machine-readable compatibility metadata for deployment gates.
- Added typed and legacy semantic-trigger wire fixtures plus an opt-in, read-only daemon compatibility test.

### Compatibility

- Graph automation reconciliation and revision-fence helpers require the matching additive Mycel API and daemon v0.22 contract.
- `mycel-go-sdk v0.22.0` is the approved immutable v0.22 target. SDK v0.21.x remains available for the v0.21 API/daemon line.

## [v0.21.1] - 2026-10-30

### Added

- Added typed direct-semantic search and hard-eligibility filter helpers over the existing v0.21 contract, preserving opaque continuation tokens and daemon-owned diagnostics.

### Compatibility

- Requires Mycel API/daemon v0.21.0 or later for direct-semantic pagination and filter support. This additive SDK release introduces no protobuf or wire change.

## [v0.21.0] - 2026-10-27

### Added

- Regenerated Go bindings for channel-owned Search queries; deprecated top-level `SearchRequest.query` is removed and callers must populate `lexical.query` and/or `semantic.query`.
- Regenerated Go bindings for the enum-only `SemanticTriggerPolicy.events` contract; the legacy string representation and transitional `event_types` field are removed. This is intentionally source- and wire-incompatible with earlier unreleased bindings.
- Regenerated Go bindings for direct semantic pagination, hard-eligibility filters, safe result provenance, and Admin semantic reliability/rebuild diagnostics.
- Added semantic provider-budget policy, authenticated enforcement-capability discovery, retained-scope, and immutable attempt-event bindings.
- Regenerated procedure-inference attempt polling, typed automation-run, procedure control-barrier, and procedure/binding Intelligence Access bindings.
- Regenerated vector-store UUID identity, normalized key/display-name uniqueness documentation, and structured catalog-conflict bindings.

### Compatibility

- Removing top-level `SearchRequest.query` is intentionally source-incompatible. Search callers must migrate to the query field for each enabled retrieval channel.
- Generated additions require a daemon advertising the corresponding semantic reliability capability when applications depend on the new RPCs.
- `AdminSemanticMaintenanceServiceClient` and `AdminSemanticMaintenanceServiceServer` add reliability-status, rebuild, provider-budget capability/status, retained-scope, and immutable attempt-event methods. Custom interface implementations, mocks, and test doubles must implement them; servers embedding `UnimplementedAdminSemanticMaintenanceServiceServer` inherit forward-compatible stubs.
- Client and Admin automation service interfaces gain procedure-attempt query/polling and procedure enable/disable methods. Custom interface implementations and mocks must add them; embedded generated unimplemented servers remain forward-compatible.

## [v0.20.1] - 2026-10-20

### Fixed

- Regenerated committed Go protobuf/gRPC bindings from `mycel-api v0.20.1` so session, structured-query, and domain-export comments describe read-only operations as repeatable reads pinned to `base_revision`.

### Compatibility

- Documentation-only generated-binding correction. Go APIs and protobuf wire behavior are unchanged from v0.20.0; use with Mycel daemon/API v0.20.1 or later in the v0.20 line for the corrected public contract documentation.

## [v0.20.0] - 2026-10-19

### Added

- Added durable graph transaction commit idempotency helpers with explicit principal/space/domain-scoped keys, preserved request identity, and access to original commit/replay metadata.
- Added caller-bounded retry helpers that retry only ambiguous commit outcomes by default and preserve cancellation, transaction ID, scope, and key.
- Regenerated committed Go protobuf/gRPC bindings from `mycel-api v0.20.0`, including commit idempotency fields and cluster runtime diagnostics.

### Compatibility

- Best used with Mycel daemon/API v0.20.0. Existing non-idempotent transaction commit helpers remain supported, and retries remain opt-in.

## [v0.19.0] - 2026-10-09

### Removed

- Removed legacy space ACL grant helpers (`GrantSpaceUser`, `GrantSpacePrincipal`, and `SpaceGrantInfo`) and regenerated bindings after the admin space grant RPC was removed from `mycel-api`.

### Compatibility

- Best used with Mycel daemon/API v0.19.0 for matching identity scoped space access semantics. Callers should use identity role/capability grant helpers instead of legacy space ACL helpers.

## [v0.18.0] - 2026-10-07

### Added

- Regenerated Go protobuf/gRPC bindings for `mycel-api` v0.18.0, including asynchronous cluster backup operation contracts, lifecycle states, cancellation flow, retry hints, and readiness blockers.
- Added `AdminClient` helper methods for async cluster backup start, status, cancellation, listing, and backup-set validation.

### Changed

- Updated backup helper documentation to steer cluster backup callers toward the asynchronous operation API.

### Compatibility

- Best used with Mycel daemon/API v0.18.0 for matching async cluster backup operation semantics.

## [v0.17.0] - 2026-09-30

### Added

- Regenerated Go protobuf/gRPC bindings for `mycel-api` v0.17.0, including client space export job APIs, admin Raft snapshot APIs, and graph checkpoint/index status fields.

## [v0.16.0] - 2026-09-24

### Added

- Regenerated Go protobuf/gRPC bindings for `mycel-api` v0.16.0, including graph reference replacement messages and results.
- Added `GraphClient.ReplaceReferences` for transaction-scoped server-side reference reconciliation.

## [v0.15.0] - 2026-09-18

### Added

- Regenerated Go protobuf/gRPC bindings for `mycel-api` v0.15.0, including dimensioned cluster readiness fields.

## [v0.12.0] - 2026-09-09

### Added

- Regenerated Go protobuf/gRPC bindings for hybrid search API additions, including weighted fusion options, metadata filters, and source diagnostics.

## [v0.11.0] - 2026-09-07

### Added

- Regenerated Go protobuf/gRPC bindings for the lexical search APIs and exposed thin `Client.Search` and `AdminClient.LexicalMaintenance` service clients.

## [v0.9.0] - 2026-08-31

### Added

- First public-release baseline for the MycelDB Go SDK.
- Open-source project documentation: contributing guide, security policy, code of conduct, changelog, pull request template, issue templates, and README badges.
- README environment configuration table with variable defaults and descriptions.

### Changed

- Regenerated committed Go protobuf/gRPC bindings from the matching `mycel-api` API contract so tagged Go module releases are self-contained.
- Documented generated-binding policy, SDK compatibility expectations, and repository boundaries.

## Release notes policy

For each release, add a dated section such as:

```md
## [v0.9.0] - YYYY-MM-DD

### Added
### Changed
### Deprecated
### Removed
### Fixed
### Security
```

Include compatibility notes for exported SDK helpers, authentication behavior, timeout/retry behavior, TLS behavior, generated API bindings, and any required matching `mycel-api` tag or commit.
