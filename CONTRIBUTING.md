# Contributing to Seed Generator

Follow the proposed [Cloud Compute contribution process](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/CONTRIBUTING.md), [standards](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/standards.md) and [styles](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/styles.md).
These links pin the reviewed draft while the standards repository has no release tag.

1. Discuss new behavior or contract changes in an issue first.
1. Branch from `main` using `type/number-description` when an issue exists.
1. Run the [local examples](README.md#run-locally-with-docker).
   From the repository root, run `docker build --target builder -t seed-generator:builder .` followed by `docker run --rm seed-generator:builder make test`.
   With Go 1.26 or later and Make installed locally use `CGO_ENABLED=0 make build test`.
   The existing `TestComputeModel` reads and writes `internal/exampledata`, which is absent in a fresh clone.
   Report this failure separately and leave the tracked fixtures in `internal/testdata` intact.
1. Include reproducible inputs and before/after results for changes to seed sequences.
1. Update the [changelog](CHANGELOG.md) and open a focused pull request with a Conventional Commit title.
   Link the issue and report tests, compatibility for registered images, SDK impact, fixture updates and deviations.
   Request two reviewers for changes to credentials, wire contracts, CI or the Dockerfile.
   Wait for approval and passing required checks before merge.
