# Seed Generator (Plugin)

Seed Generator assigns reproducible random seeds to plugins in a stochastic simulation.
Events in a block share a block seed, and blocks in a realization share a realization seed.

## Run locally with Docker

Build the local image from the repository root, then mount the [examples](examples) directory as `/model`.
These commands work in PowerShell or Bash with Docker running Linux containers.
The examples need no cloud credentials or network access at runtime.

```bash
docker build --pull -f Dockerfile.prod --build-arg VERSION=v0.0.1 -t seed-generator-plugin:v0.0.1 .
cd examples
docker run --rm --env-file .env-mnt -v "${PWD}:/model" seed-generator-plugin:v0.0.1
```

Open `output/block-generation-fixed-length.json`.
You should see two blocks covering events 1–2 and 3–4.
If Linux reports a permission error, add `--user "$(id -u):$(id -g)"` after `docker run` in Bash so the container can write to your checkout.

## Choose actions

Stay in `examples` and run any of these commands independently.
Each overrides only the payload selected by [`.env-mnt`](examples/.env-mnt).

```bash
docker run --rm --env-file .env-mnt -e CC_PAYLOAD_ID=block-generation -v "${PWD}:/model" seed-generator-plugin:v0.0.1
docker run --rm --env-file .env-mnt -e CC_PAYLOAD_ID=block-all-seed-generation -v "${PWD}:/model" seed-generator-plugin:v0.0.1
docker run --rm --env-file .env-mnt -e CC_PAYLOAD_ID=block-event-seed-generation -v "${PWD}:/model" seed-generator-plugin:v0.0.1
docker run --rm --env-file .env-mnt -e CC_PAYLOAD_ID=realization-seed-generation -v "${PWD}:/model" seed-generator-plugin:v0.0.1
```

| Payload | Input | Result in `output/` |
| --- | --- | --- |
| [block-generation-fixed-length](examples/block-generation-fixed-length/payload) | Counts in payload | `block-generation-fixed-length.json` — two fixed blocks |
| [block-generation](examples/block-generation/payload) | Counts and seed in payload | `block-generation.json` — two variable blocks covering five events |
| [block-all-seed-generation](examples/block-all-seed-generation/payload) | [Blocks](examples/inputs/blocks.json) | `block-all-seed-generation.json` — four seed sets in event order |
| [block-event-seed-generation](examples/block-event-seed-generation/payload) | [Blocks](examples/inputs/blocks.json) and event ID | `block-event-seed-generation-1.json` — one seed set for event 1 |
| [realization-seed-generation](examples/realization-seed-generation/payload) | [Model](examples/inputs/model.json) and event ID | `realization-seed-generation-1.json` — one seed set for event 1 |

The filesystem store (`CC_STORE_TYPE=FS`) reads `$CC_FSB_ROOT_PATH/$CC_PAYLOAD_ID/payload`.
Each extensionless `payload` file contains JSON.
The local DataStore resolves input and output paths relative to `/model`.
The two single-event examples use `CC_EVENT_IDENTIFIER=1` for both the event and the filename.
Add `-e CC_EVENT_IDENTIFIER=3` before the image tag to process event 3.
Rerunning the same example replaces its output.

For a given plugin, inspect `event_seed`, `block_seed` and `realization_seed` under `seeds.demo`.
Keep the same action, image, initial seeds, block order and plugin order to reproduce a run.
With the same blocks, initial seeds and ordered plugins, `block-event-seed-generation`
returns the matching entry from `block-all-seed-generation`. For blocks starting
at event 1, event N corresponds to array index N−1. Older single-event block
images skipped one extra group of draws in each stream. Keep the previous
image to reproduce those seeds. Bulk and realization-only outputs are unchanged.

## Action reference

The SDK executes actions in payload order.
Each sample uses a single action with matching `name` and `type`.
See the guides for [block generation](internal/actions/block-generation-action.md), [all events](internal/actions/block-all-seed-generation-action.md), [one block event](internal/actions/block-event-seed-generation-action.md) and [realization seeds](internal/actions/realization-seed-generation-action.md).

## Sizing

The model runs serially.
Both block readers load all blocks into memory, and bulk generation retains one seed set per event per plugin.
Measure peak memory and CPU with representative inputs before scaling up.

## Development

Open the repository in a Dev Container or use [Dockerfile.dev](Dockerfile.dev) directly from the repository root.

```bash
docker build --pull -f Dockerfile.dev -t seed-generator-plugin:dev .
docker run --rm -it -v "${PWD}:/workspace" seed-generator-plugin:dev
```

Run `make build` inside the container.
Both builds install Go 1.27.5 on Ubuntu 24.04 with `GOROOT=/usr/local/go` and `GOPATH=/go`.
[Dockerfile.prod](Dockerfile.prod) fetches and verifies modules before compiling offline.
It requires the source tree and network access for dependencies, with no host Go toolchain, Git history or development image required.
Release builds supply `VERSION` and `VCS_REF` for startup logs.
The production image runs the static binary as UID 65532 on `scratch`.
The module requires Go 1.26.0 or later.
See [Contributing](CONTRIBUTING.md) for build and test commands, the [standards guide](standards.md) for review criteria and the [MIT license](LICENSE) for reuse.
