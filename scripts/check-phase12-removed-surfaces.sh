#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

fail=0
for path in \
  semantic.go \
  semantic_test.go \
  search_test.go \
  compatibility_semantic_trigger_test.go \
  compatibility_semantic_trigger_daemon_test.go \
  gen/go/mycel/client/v1/search.pb.go \
  gen/go/mycel/client/v1/semantic.pb.go \
  gen/go/mycel/admin/v1/intelligence_access.pb.go \
  gen/go/mycel/admin/v1/lexical_maintenance.pb.go \
  gen/go/mycel/admin/v1/semantic.pb.go \
  gen/go/mycel/admin/v1/semantic_maintenance.pb.go \
  gen/go/mycel/admin/v1/semantic_migration.pb.go; do
  if [[ -e "$path" ]]; then
    echo "phase 12 removal check failed: obsolete SDK file remains: $path" >&2
    fail=1
  fi
done

forbidden='(AdminIntelligenceAccess(Profile|Credential|Grant|Policy|Usage)Service|AdminSemantic(Service|MaintenanceService|MigrationService)|AdminLexicalMaintenanceService|mycel\.client\.v1\.(SemanticService|SearchService)|SemanticSearchRequest|DomainSemanticMode)'
hits="$(rg -n "$forbidden" . --glob '*.go' --glob '!**/*_test.go' --glob '!scripts/check-phase12-removed-surfaces.sh' || true)"
if [[ -n "$hits" ]]; then
  echo "phase 12 removal check failed: removed SDK symbols remain" >&2
  printf '%s\n' "$hits" | sed 's/^/  /' >&2
  fail=1
fi

if [[ "$fail" -ne 0 ]]; then
  exit 1
fi

echo "phase 12 removed-surface checks passed"
