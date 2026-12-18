# Seed regression tests

Run the following from the repository root in Bash.
The first command tests the native plugin and the last runs the same five payloads in the production image.

```bash
go test -count=1 -shuffle=on ./...
docker build -f Dockerfile.prod -t seed-generator-plugin:ci .
SEED_TEST_IMAGE=seed-generator-plugin:ci go test -count=1 -v -run '^TestExamples$' .
```

Each action runs twice with a fresh output directory.
Docker uses the checked-in [environment file](../examples/.env-mnt), a read-only examples mount and no network.
Each result must match its [baseline](golden) after removing insignificant JSON whitespace.
The absolute tolerance is zero because even a one-unit change in a 64-bit seed can change a downstream simulation.
The single-event block baseline is one JSON object. It must match the first
entry of the bulk array for the shared input blocks and event identifier 1.

## Baseline provenance

The original reference outputs came from commit `a90e02f` on Windows amd64 using Go 1.27.5 with CGO disabled and dependencies pinned in [go.mod](../go.mod) and [go.sum](../go.sum).
The native run used `go build -mod=readonly -trimpath -o seed.exe .` and the five [example commands](../README.md#choose-actions) with the container mount point mapped to a temporary filesystem directory.

The corrected single-event object was taken directly from element zero of the
unchanged [bulk baseline](golden/block-all-seed-generation.json) at `f2bcf0c`,
preserving the integer text. For plugin `demo`, event 1 now uses event seed
`6278013164014963327` instead of `2673062197574995715`.

To reproduce the current outputs, build the production image from the corrected source and run all five [local examples](../README.md#run-locally-with-docker).
Compare the files in `examples/output` with `testdata/golden`.
Review changes to seeds, plugin order, block boundaries and downstream compatibility before updating any baseline.
Tests never rewrite the reference files.
