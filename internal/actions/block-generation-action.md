# Block Generation Action

## Description

The Block Generation Action is responsible for creating synthetic event data blocks. It generates event data that can be used for testing, simulation, or demonstration purposes. The action supports both fixed-length and variable-length block generation modes, allowing flexibility in how event data is structured and organized.

## Implementation Details

The action implements the `cc.ActionRunner` interface and uses a `BlockGenerator` to create event data blocks. It supports two modes:
1. `block-generation` samples Poisson block lengths.
2. `block-generation-fixed-length` uses `target_events_per_block` exactly and ignores `seed`.

The generated blocks are either stored in an event store or written to a data source, depending on the configuration.

## Process Flow

1. Initialize action with configuration parameters
2. Determine generation mode (fixed-length or standard)
3. Create `BlockGenerator` with specified parameters
4. Generate blocks using appropriate method
5. Marshal blocks to JSON format
6. Store blocks in configured output destination (eventstore or data source)

## Configuration

### Environment

No specific environment variables required.

---

### Attributes

### Action

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| `target_total_events` | int64 | Yes | Minimum count, rounded up to a complete realization |
| `blocks_per_realization` | int32 | Yes | Number of blocks per realization |
| `target_events_per_block` | int32 | Yes | Target number of events per block |
| `seed` | int64 | No | Random seed for reproducible results (default: 1234) |
| `outputdataset_name` | string | Yes | Name of the output dataset |
| `store_type` | string | Yes | Use `file` for JSON output |


### Global

No global attributes are required.

---
## Input Configuration

No explicit inputs required beyond the action attributes.

### Input Data Sources

No input data sources required.

## Output Configuration
Use `outputdataset_name` for the event store recordset or the payload output DataSource with path key `default`.

## Run locally

Follow the [Docker quick start](../../README.md#run-locally-with-docker) and select the [block-generation payload](../../examples/block-generation/payload).
The [fixed-length payload](../../examples/block-generation-fixed-length/payload) uses the same attributes with a constant block size.

## Outputs

### Format

JSON array of block objects.

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `realization_index` | int | Realization index which is 1-indexed |
| `block_index` | int | Block index which is 1-indexed |
| `block_event_count` | int | Number of events in the block |
| `block_event_start` | int | Starting event number for the block |
| `block_event_end` | int | Ending event number for the block |


## Error Handling
Errors are logged to the compute environment and processing will stop on error
