# Releasing the Mycel Go SDK

This procedure is specific to `MycelDB/mycel-go-sdk`. Shared release policy is
tracked in [Mycel #442](https://github.com/MycelDB/mycel/issues/442), including the
canonical runbook at `MycelDB/mycel:docs/operations/releasing-components.md`.
Reconcile cross-component policy changes there. This procedure is not approval
for a release or deployment.

The installable artifact is the public root Go module
`github.com/myceldb/mycel-go-sdk@vMAJOR.MINOR.PATCH`, backed by an immutable Git
version tag and committed Go bindings under `gen/go/`. The GitHub Release is a
separate notes and source-archive record. No binary, package upload, image,
registry credentials, daemon promotion, or deployment is needed for ordinary
SDK publication. Go's public proxy and checksum database read the source tag;
there is no separate Go proxy upload step.

## How the API and Go SDK versions evolve

**Share the major/minor line; version patches independently.**
`mycel-go-sdk vX.Y.Z` must generate from an approved, published
`mycel-api vX.Y.P` tag on the same `vX.Y` line. The patch numbers `Z` and `P`
need not match, and neither repository has to publish when the other does.
Publish the API revision first when the SDK adopts it. Every SDK release must
record the exact API tag **and peeled commit** used for generation and the
supported daemon lines. Sharing `vX.Y` does not imply support for every API
patch or prove a daemon implements a particular RPC or feature.

- **SDK-only patch:** `mycel-go-sdk v0.27.1` can fix a helper while still pinned
  to `mycel-api v0.27.0`. Do not create an API tag merely to match the SDK tag.
- **API contract change:** releases normally use `vX.Y.0`. A backward-compatible
  addition or change opens a new minor line (for example `mycel-api v0.28.0`). A
  breaking contract change follows the shared breaking-version policy: a new
  major on stable lines, or an explicitly reviewed new minor while pre-v1. Do
  not use API patch releases for schema, generated public API, or promised
  behavior changes. A documentation edit that changes what callers may rely
  on is a contract change, even if the protobuf declarations are unchanged.
- **API documentation only:** ordinarily leave editorial changes untagged. If
  a published correction is useful, an API patch tag is an exception for
  documentation that leaves the public contract unchanged. It does not require
  a Go SDK release or a pin update. Record why it is editorial and verify that
  it does not change generated public APIs or wire behavior.
- **New SDK line:** release the matching SDK line when it adopts the new API
  contract; the API release does not require a same-day SDK release. For a
  breaking line, plan the API, daemon, and SDK migration together and document
  supported pairs and source breaks. Existing published tags remain unchanged.

The tradeoff is that SDK-only changes which require a minor or major bump cannot
advance that line independently. Coordinate them with the next shared line or
review an explicit policy exception. Respect Go semantic import versioning; do
not call a source-breaking SDK change a patch just to keep the lines aligned.

## Which changes need a release?

| Change | Go SDK decision and validation |
| --- | --- |
| SDK helper/API, generated bindings, or dependency/toolchain change users need | Release the SDK if it should be available to tagged consumers. Re-run exact-input SDK checks, a consumer build, and product tests for affected behavior. A dependency/toolchain change needs checks across promised Go versions. |
| New API contract or supported daemon line that the SDK adopts | Release the updated bindings/helpers when available. Pin an already published API revision; verify changed RPCs, fields, and error/migration behavior with a daemon that implements them. Test each supported line affected by the change; a fixture does not prove live compatibility. |
| Daemon patch, API editorial change, or downstream app/Rust/Console/Lab release | No SDK release solely because the other version changed. Keep the existing pin if it remains compatible and there is no SDK change to distribute. |
| Runbook, CI-only, or other maintainer-only change | Normally no SDK release. If recovering publication of an unchanged tested product, reuse product evidence only after review of the exact inputs and tree; recheck the affected publication step. |

## Ordinary release

1. **Approve scope and pin inputs.** The SDK maintainer and release reviewer record
   the proposed stable tag, candidate SDK commit and tree, previous stable tag and
   peeled commit, exact API tag and peeled SHA, supported daemon lines and exact
   test-daemon identities (commit/image digest), supported Go toolchain range,
   generation inputs, test plan, and release notes. In a checkout with `origin`
   set to `https://github.com/MycelDB/mycel-go-sdk.git`, set `baseline_tag`,
   `api_tag`, and `tag` to those reviewed version names and verify:

   ```sh
   git ls-remote origin refs/heads/main refs/heads/develop \
     "refs/tags/$baseline_tag" "refs/tags/$baseline_tag^{}" \
     "refs/tags/$tag" "refs/tags/$tag^{}"
   git ls-remote https://github.com/MycelDB/mycel-api.git \
     "refs/tags/$api_tag" "refs/tags/$api_tag^{}"
   gh release view "$tag" --repo MycelDB/mycel-go-sdk
   ```

   Use a role that can see draft Releases. An auth or transport error is not
   proof of absence. Stop on unexpected refs, an occupied proposed tag or
   Release, an unapproved break, or an API pin that cannot be verified.

   Confirm the SDK and pinned API tags share the same major/minor version.
   Record the peeled SHA in `.release/mycel-api-ref` and the corresponding tag
   in `.release/mycel-api-tag`. Confirm the root `module` directive with `go mod edit -json`, the `go`
   directive and effective minimum Go toolchain, semantic version format, and
   semantic import versioning (the current root path is valid for v0/v1; v2+
   requires a separately reviewed module-path transition). Call out even pre-v1
   source breaks. Update `CHANGELOG.md`, the README compatibility matrix, and
   `.release/mycel-compatibility.json` plus its test as applicable. Follow the
   existing manifest schema. Record the tested SDK input revision and the final
   tag target separately: the in-tree `source_revision` is not the Git tag's
   commit identity and must not try to include its own containing commit SHA.

2. **Test the exact source.** Use clean, disposable SDK and API checkouts. Confirm
   their full SHAs against the release record. From the SDK checkout:

   ```sh
   set -euo pipefail
   test "$(git rev-parse HEAD)" = "$sdk_sha"
   sdk_status=$(git status --porcelain --untracked-files=all)
   test -z "$sdk_status"
   test "$(git -C "$api_root" rev-parse HEAD)" = "$api_sha"
   api_status=$(git -C "$api_root" status --porcelain --untracked-files=all)
   test -z "$api_status"
   bash scripts/check-api-pin.sh verify "$api_root" "$tag"
   GOWORK=off make test-committed
   GOWORK=off go vet ./...
   GOWORK=off go build ./...
   GOWORK=off MYCEL_API_ROOT="$api_root" make generate
   sdk_status=$(git status --porcelain --untracked-files=all)
   test -z "$sdk_status"
   ```

   `make test-committed` runs the removed-surface check and `go test ./...`
   without generation. Run it before `make generate`, which **rewrites**
   `gen/go`; do not regenerate in a dirty checkout. `scripts/generate-proto.sh`
   currently pins Buf `v1.50.1`,
   `protoc-gen-go@v1.36.11`, and `protoc-gen-go-grpc@v1.5.1`; record the versions
   actually used and the `buf.gen.yaml` input. Stop on generation drift; review
   regenerated changes in the source PR rather than fixing them at publication.
   Include focused tests for affected helpers and, as applicable, the managed
   daemon compatibility results. Record exact commands, identities and results,
   including any skipped checks. A compile, fixture, or dry run is not a live
   daemon pass. Leave running services alone; obtain separate approval for live
   work.

   `.github/workflows/ci.yml` (`CI`, job `test`) checks out the committed API
   SHA with no branch fallback. It tests and builds committed bindings first,
   then regenerates and rejects any drift. PRs to `main` and SDK tag runs also
   verify the published API tag against the pin and the SDK release metadata.
   Development PRs can test an exact API commit before its tag is published.
   CI runs on PRs, pushes to `develop` and `v*` tags, and manual dispatch;
   do not assume it runs automatically on a push to `main`.

3. **Promote to `main`.** The maintainer approves promotion of the exact tested
   SDK source through a PR. `.github/workflows/validate-pr-source.yml` admits
   same-repository `develop` or `hotfix/*` heads into `main`; wait for the
   required `test` and `validate-pr-source` checks and normal protection. Read
   back the promoted `main` SHA and tree. If the merge SHA changes but the tree
   is identical to the tested source, record both. If the tree changed, stop
   and rerun the affected checks on the exact candidate before requesting tag
   approval. A protected PR merge is not approval to publish a tag.

4. **Publish only the approved tag.** The release maintainer approves the exact
   version/source pair; the release operator reconfirms the canonical push URL,
   `main` SHA, and proposed tag/Release absence, then creates only that tag
   (sign if required by shared policy). Set `source_sha` to the approved full
   `main` commit, not the manifest's `source_revision`:

   ```sh
   git tag -a "$tag" "$source_sha" -m "Mycel Go SDK $tag"
   git push --force-with-lease="refs/tags/$tag:" origin "refs/tags/$tag:refs/tags/$tag"
   git ls-remote --tags origin "refs/tags/$tag" "refs/tags/$tag^{}"
   gh run list --repo MycelDB/mycel-go-sdk --workflow ci.yml --event push \
     --branch "$tag" --commit "$source_sha"
   ```

   The lease requires absence; it must never be changed into a lease to move an
   existing tag. Read back the tag object (`git rev-parse "refs/tags/$tag"`)
   and peeled commit separately. Require the exact tag-push CI to pass and
   verify its SDK and API inputs. A tag is already consumable without the
   GitHub Release; do not wait until after tagging to do candidate checks.

5. **Verify as a user, then publish notes separately.** In a new disposable Go
   module, use a supported Go toolchain, a fresh module cache, no `go.work`, no
   `replace` or local SDK checkout, and normal public proxy/checksum verification:

   ```sh
   export GOENV=off GOWORK=off GOTOOLCHAIN=local GOFLAGS='' GOPRIVATE=''
   export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
   export GONOPROXY=none GONOSUMDB=none GOMODCACHE="$(mktemp -d)"
   module=github.com/myceldb/mycel-go-sdk
   go mod init example.com/mycelsdk-release-check
   go mod download -json "$module@$tag"
   cat > sdk_test.go <<'EOF'
   package releasecheck

   import (
       _ "github.com/myceldb/mycel-go-sdk"
       _ "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
   )
   EOF
   go get "$module@$tag"
   go list -m -json "$module"
   go test -mod=readonly ./...
   ```

   Check module path, exact version, absence of replacement, and download
   checksums, and compare any origin SHA supplied by the proxy to the peeled
   remote tag. Retain output and compiler version. Then, if approved separately
   for the exact reviewed notes and tag, publish a GitHub Release with no custom
   assets. Do not change GitHub's Latest designation unless approved:

   ```sh
   gh release create "$tag" --repo MycelDB/mycel-go-sdk --verify-tag \
     --title "Mycel Go SDK $tag" --notes-file "$notes_file" --latest=false
   gh release view "$tag" --repo MycelDB/mycel-go-sdk --json \
     tagName,name,body,isDraft,isPrerelease,assets,url
   ```

   Read back tag/target, successful CI, public module download and consumer
   results, and (if published) reviewed notes and stable Release state. Record
   these in the release evidence with each approval. Closing issues or rolling
   out a daemon/application is a separate decision.

## Stop and recover

No extra approval is needed for read-only checks. Approvals are distinct for
actual source promotion, tag push, and GitHub Release publication; bind each
one to its exact inputs. Budget roughly 5–15 minutes for a warm SDK check,
plus cold dependency/generator downloads and hosted queue time; plan managed
daemon tests separately. Protect the evidence directory, and do not keep tokens
or raw credentials in logs.

After an ambiguous write, read back Git ref, exact CI run, module proxy and
checksum results, and Releases (including drafts) before doing anything else.
If the tag is correct and only the approved notes step is missing, do not push
the tag again. If the public proxy is not yet serving the correct version,
retain the error and recheck read-only after propagation; do not retag or
bypass checksum verification. On an unexpected tag, checksum, artifact, CI
input, or Release state, stop for maintainer review. Never delete or move an
existing stable tag to reuse its version. If published source needs a fix,
plan a new version under the shared recovery policy.

## First SDK release or new distribution channel

Before using the ordinary procedure, review canonical, case-sensitive module
path; initial semantic version and immutable baseline (or why none exists);
public repo/proxy/checksum accessibility; branch/tag protection; scoped maintainer
and operator permissions; the API pin; supported Go and daemon versions; and
what users actually download. Rehearse tag/CI/readback privately without using
the real module's version namespace. A private or alternative registry is a
new channel, not part of this SDK's current source-tag publication; require a
separate reviewed approval, credentials policy, and independent consumer check.
