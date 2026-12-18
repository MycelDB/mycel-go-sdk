.PHONY: generate check-phase12-removed-surfaces test test-committed

generate:
	./scripts/generate-proto.sh

check-phase12-removed-surfaces:
	./scripts/check-phase12-removed-surfaces.sh

test: generate check-phase12-removed-surfaces
	go test ./...

test-committed: check-phase12-removed-surfaces
	go test ./...
