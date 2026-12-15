# Changelog

## [Unreleased]

### Added

- One local Docker environment file, five standalone action payloads and contributor instructions.
- Set `CC_LOGGING_LEVEL` to control log verbosity. The default is `INFO`.

### Changed

- Use `Dockerfile.dev` for development and `Dockerfile.prod` for standalone production builds. Both use Go 1.27.5.
- Startup and action logs now use RAS Runner's JSON format on stdout and include plugin, event, manifest and payload identifiers.
- The startup record reports `version`, `build` and `date`. Successful runs end with `Finished` at the default log level.
- Initialization and action failures now emit a single `ERROR` record with `error` and `exit_code` fields.

### Fixed

- Corrected action configuration examples and seed output descriptions.
