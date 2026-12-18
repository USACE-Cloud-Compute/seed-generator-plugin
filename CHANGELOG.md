# Changelog

## [Unreleased]

### Added

- Pull requests now test all five example actions twice against fixed outputs, both locally and in the production Docker image.
- One local Docker environment file, five standalone action payloads and contributor instructions.
- Set `CC_LOGGING_LEVEL` to control log verbosity. The default is `INFO`.

### Changed

- Use `Dockerfile.dev` for development and `Dockerfile.prod` for standalone production builds. Both use Go 1.27.5.
- Startup and action logs now use RAS Runner's JSON format on stdout and include plugin, event, manifest and payload identifiers.
- The startup record reports `version`, `build` and `date`. Successful runs end with `Finished` at the default log level.
- Initialization and action failures now emit a single `ERROR` record with `error` and `exit_code` fields.

### Fixed

- Align single-event block seeds with bulk generation for every plugin.
  This changes event, block and realization seeds from `block-event-seed-generation`.
  Bulk generation and `realization-seed-generation` retain their existing sequences.

- Replaced the test that wrote to a missing fixture directory with checks for realization boundaries and seed grouping.
- Corrected action configuration examples and seed output descriptions.
