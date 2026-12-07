# Unix /tmp attachment save paths problem

## Key definitions and abbreviations

MCP and agent are defined in the [Yandex 360 OAuth glossary](../yandex-360-oauth/glossary.md).

## Context

When `YANDEX_MCP_ATTACH_DIR` is not set, MCP validates attachment `save_path` destinations against a default write scope: the system temporary directory (`os.TempDir()`) and non-hidden subdirectories of the user home directory.

## Observed problem

- PRM.01: On Unix systems where `TMPDIR` is set to a custom directory distinct from `/tmp` (for example, a per-run sandbox directory such as `/tmp/oacp-1000/.../run-...`), an agent or user requesting to save an attachment to `/tmp/...` is rejected when `YANDEX_MCP_ATTACH_DIR` is unset. Validation checks only `os.TempDir()` and the user home directory, so standard `/tmp/...` destinations fail even though `/tmp` is the standard Unix temporary directory.

## Affected audience

Users and agents running `yandex-mcp` on Unix systems in environments that customize `TMPDIR` without setting `YANDEX_MCP_ATTACH_DIR`.

## Evidence

- `isWithinTempDir` in `internal/tools/attachments/policy.go` resolved and checked only `os.TempDir()`.
- `formatDefaultAllowedPaths` in `internal/tools/attachments/policy.go` listed only `os.TempDir()` alongside the home directory.

## Impact

HIGH: attachment downloads targeting `/tmp/...` fail unless the caller redirects the destination to `TMPDIR` or the home directory, or configures `YANDEX_MCP_ATTACH_DIR`.

## Current state

On Unix, `os.TempDir()` returns `$TMPDIR` when set. When `$TMPDIR` differs from `/tmp`, `isWithinTempDir` returns `false` for paths under `/tmp`, causing `validateAttachmentDirectory` to fall back to `validateWithinHomeDir` and reject the path.

## Desired state

On Unix systems without `YANDEX_MCP_ATTACH_DIR`, a `save_path` inside `/tmp` is accepted alongside `os.TempDir()` and the allowed home directory scope, while preserving exact-root rejection and symlink containment safety.

## Problem boundary

The problem covers default temporary directory validation on Unix when `YANDEX_MCP_ATTACH_DIR` is unset. Explicit `YANDEX_MCP_ATTACH_DIR` allowlists, Windows behavior, home directory containment rules, and symlink containment checks remain unchanged.

## Assumptions

No assumptions.

## Open questions

None about the problem.
