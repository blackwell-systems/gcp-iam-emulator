# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.11.1] - 2026-12-20

Conditional bindings now match Google IAM: a failed condition on one binding no longer hides another binding that grants. **This makes authorization more permissive in one case**: a policy with a failing conditional binding and a separate granting binding used to deny and now allows.

### Fixed

- A binding whose condition fails no longer ends the permission check. Before, the first binding that matched the principal and failed its condition denied the request, even when a later binding granted the permission. Now any matching binding that grants it allows the request, in any order, as in Google IAM. A request is denied only when no binding grants, and the denial reports the first failed condition.

## [0.11.0] - 2026-12-06

The built-in Cloud KMS roles now use the permission names Cloud KMS checks and match Google's role definitions. **Read Breaking changes before upgrading; pair this release with gcp-kms-emulator v0.12.0.**

### Breaking changes

- The built-in Cloud KMS roles use the permission names Cloud KMS methods check, and match Google's role definitions. Pair this release with gcp-kms-emulator v0.12.0 or later, which checks the same names.
  - Encrypt and decrypt are `cloudkms.cryptoKeyVersions.useToEncrypt` and `.useToDecrypt`; `cloudkms.cryptoKeys.encrypt` and `.decrypt` do not exist in Cloud KMS and are gone. Custom roles that list the old names need updating.
  - `roles/cloudkms.admin` manages key rings, keys, versions and import jobs (now including `cryptoKeyVersions.restore` and the `importJobs` permissions) but no longer grants encrypt or decrypt: in Cloud KMS the admin role cannot use keys. Grant `roles/cloudkms.cryptoOperator` or a narrower role alongside it.
  - `roles/owner`, `roles/editor` and `roles/viewer` grant the renamed permissions, plus signing, verification, public key, decapsulation and import job permissions where they apply.

### Added

- Built-in Cloud KMS roles: `roles/cloudkms.cryptoOperator`, `cryptoKeyEncrypter`, `cryptoKeyDecrypter`, `signer`, `signerVerifier`, `verifier`, `publicKeyViewer`, `decapsulator` and `importer`

### Changed

- The release workflow takes its Go version from `go.mod`; it pinned Go 1.24 while the module requires 1.25

## [0.10.2] - 2026-04-06

### Changed

- Bumped `gcp-emulator-auth` to v0.4.1 (restores `pkg/trace/writer.go` needed for trace emission)
- Added `git` to Docker builder stage for private module downloads

## [0.10.1] - 2026-04-03

### Changed
- README: replaced deprecated `gcp-iam-control-plane` references with `gcp-emulator`
- README: added Eventarc emulator to Related Projects

## [0.10.0] - 2026-04-03

### Changed
- **REST gateway migrated from hand-rolled HTTP to grpc-gateway v2** — HTTP handlers are now auto-generated from the IAM proto definitions, ensuring full API compatibility with real GCP
- REST gateway now returns correct HTTP status codes and structured GCP-format error responses
- Malformed JSON request bodies now return 400 instead of being silently accepted

### Added
- `Register()` composition hook for unified `gcp-emulator`
  - Accepts `WithPolicyFile`, `WithTrace`, `WithAllowUnknownRoles` options
- `NewGatewayHandler()` for mounting IAM REST gateway in unified HTTP server
- `buf.gen.yaml` for reproducible grpc-gateway stub generation
- `/healthz`, `/readyz`, `/health` endpoints on REST gateway
- `jsonErrorHandler` returns clean 400 for malformed JSON bodies

### Fixed
- `Register()` no longer calls `reflection.Register`, preventing fatal duplicate registration when composing multiple emulators on one gRPC server

### Removed
- Hand-rolled HTTP REST gateway (208 lines, replaced by ~80 lines of grpc-gateway wiring)

## [0.8.0] - 2026-01-28

### Added
- **Environment Component Field**: Trace events now include `environment.component`
  - Set to "gcp-iam-emulator" for all emitted events
  - Enables distinguishing decision maker from request caller in multi-service traces
  - Complements `decision.evaluated_by` field for full observability

### Changed
- Upgraded to gcp-emulator-auth v0.3.0 (component parameter support)

## [0.7.0] - 2026-01-28

### Added
- **Structured Trace Emission**: JSONL authorization event logging
  - Implements trace schema v1.0 from `gcp-emulator-auth/pkg/trace`
  - One `authz_check` event per permission evaluated in `TestIamPermissions`
  - Captures principal, resource, permission, outcome (ALLOW/DENY), and evaluation metadata
  - Opt-in via `IAM_TRACE_OUTPUT` environment variable
  - Supports `stdout` or file path destinations
  - Graceful degradation when tracing disabled (nil writer pattern)
  - Integration test validates schema compliance
- **Authorization Observability**: Enable trace-based testing and analysis
  - Deterministic event logging for debugging authorization logic
  - Schema-versioned events for backward compatibility
  - Structured format for programmatic analysis

### Technical Details
- Environment variable: `IAM_TRACE_OUTPUT=stdout` or `IAM_TRACE_OUTPUT=/path/to/trace.jsonl`
- Schema version: 1.0 (from gcp-emulator-auth/pkg/trace)
- Event format: JSONL (one event per line)
- Backward compatibility: Existing slog trace logging preserved
- Performance: Buffered writes, explicit flush after batch emission

### Usage
```bash
# Emit traces to stdout
IAM_TRACE_OUTPUT=stdout ./server --config policy.yaml

# Emit traces to file
IAM_TRACE_OUTPUT=/tmp/authz-trace.jsonl ./server --config policy.yaml
```

## [0.5.0] - 2026-01-27

### Added
- **Integration Contract Specification**: Complete contract for emulator mesh integration
  - Canonical resource naming patterns
  - Operation-to-permission mapping requirements
  - Principal injection and propagation standards
  - IAM mode configuration (off/permissive/strict)
  - Error response formats
  - Testing requirements
  - Documentation requirements
  - Backward compatibility guarantees
- **Implementation Checklist**: Detailed checklist for new emulators joining the mesh
  - Resource naming validation
  - Permission mapping documentation
  - Principal extraction patterns
  - IAM client integration
  - Test coverage requirements

### Changed
- Clarified non-breaking, opt-in IAM integration strategy
- Refined integration contract with implementation details
- Updated documentation to emphasize reference implementation role

### Technical Details
- Integration contract defines stable API for data plane emulators
- All emulators implement same contract for consistent behavior
- Documentation improved for emulator authors

## [0.4.0] - 2026-01-26

### Added
- Group membership resolution
- CEL condition evaluation with `resource.name` context
- Trace logging mode with `--trace` flag
- Health check endpoint at `/health`
- Policy inheritance for project hierarchies

### Changed
- Improved permission check performance
- Enhanced error messages with detailed denial reasons
- Optimized role expansion algorithm

### Fixed
- Condition evaluation edge cases
- Group expansion recursion issues

## [0.3.0] - 2026-01-25

### Added
- Common Expression Language (CEL) support for conditions
- Conditional bindings with CEL expressions
- Support for `resource.name.startsWith()` and other CEL functions
- Advanced condition evaluation with logical operators

### Changed
- Policy format supports `condition` field in bindings
- Permission checks now evaluate conditions

## [0.2.0] - 2026-01-24

### Added
- `TestIamPermissions` gRPC API implementation
- Group support in policy.yaml
- Custom role definitions
- Project-level IAM bindings
- Permission checking against policy

### Changed
- Policy format expanded to include groups and projects
- IAM evaluation logic matches GCP behavior

## [0.1.0] - 2026-01-21

### Added
- Initial release
- Basic policy loading from YAML file
- Role-based access control (RBAC)
- Simple permission evaluation
- gRPC server implementation
- Docker container support
- Basic documentation

### Features
- Load policy from `policy.yaml`
- Define custom roles with permissions
- Assign roles to principals
- Evaluate permission checks
- Support for `user:`, `serviceAccount:`, `group:` principals

### Security
- Runs as non-root user in Docker
- No authentication (emulator design)
- File-based policy (no persistence)

[Unreleased]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.11.1...HEAD
[0.11.1]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.10.2...v0.11.0
[0.10.1]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.8.0...v0.10.0
[0.8.0]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.5.0...v0.7.0
[0.5.0]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/blackwell-systems/gcp-iam-emulator/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/blackwell-systems/gcp-iam-emulator/releases/tag/v0.1.0
