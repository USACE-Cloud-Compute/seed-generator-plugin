# Seed Generator standards

Seed Generator belongs to the Plugin class in the proposed [Cloud Compute standards](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/standards.md).
The central document defines the rules.
Use this guide to find evidence when reviewing a change.

| Review area | Where to check |
| --- | --- |
| Payload compatibility (STD-WIRE-001–005, 022) | Check the [example payloads](examples) against the [payload schema](https://github.com/USACE-Cloud-Compute/cc-standards/blob/main/sdk-json-contracts/schema/payload.schema.json). |
| Runtime and sizing (STD-PLG-030–036) | Review [Dockerfile.prod](Dockerfile.prod) and attach measurements for the workload described in [Sizing](README.md#sizing). |
| Action behavior (STD-DOC-001–002) | Compare the [action list](README.md#choose-actions) with the [registered handlers](internal/actions) and [seed model](internal/compute/seed-generator-model.go). |
| Review and release (STD-REV-001–008, STD-OPS-001) | Follow [Contributing](CONTRIBUTING.md) and record the released image digest. |

This is a review guide, not a conformance certification.
