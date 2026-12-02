# Repository guidance

Use synthetic fixtures and mocked transports for tests. Do not contact production services or use real credentials while testing without explicit authorization. Preserve unrelated changes and avoid printing credentials. Keep CLI and TUI behavior consistent with the operation catalog. Update documentation when behavior changes. Run `go test ./... -count=1`, `go vet ./...`, and `go build ./...` when feasible; report unrun checks and failures accurately. Do not merge or publish releases without explicit authorization.
