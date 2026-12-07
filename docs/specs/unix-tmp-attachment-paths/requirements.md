# Requirements: Allow /tmp for Unix attachment save paths

## Definitions

See [key definitions and abbreviations](problem.md#key-definitions-and-abbreviations) in the problem statement.

## Context and Problem

See the [problem statement](problem.md).

## Goal

On Unix systems, when `YANDEX_MCP_ATTACH_DIR` is not set, `yandex-mcp` allows attachment `save_path` inside `/tmp` in addition to `os.TempDir()`, with symlink safety preserved.

## Affected Scenarios

An agent or user on a Unix system with `YANDEX_MCP_ATTACH_DIR` unset and `TMPDIR` set to a directory distinct from `/tmp` saves a Tracker or Wiki attachment to a file path inside `/tmp`.

## Scope and Non-Scope

The scope covers default temporary directory containment and error-message formatting on Unix (`runtime.GOOS != "windows"`), plus documentation and unit tests. Explicit `YANDEX_MCP_ATTACH_DIR` allowlists, Windows temporary directory handling, and home directory rules are outside the scope of change and must remain unchanged.

## Requirements

### Functional Requirements

- [X] FRQ.01: On Unix systems (`runtime.GOOS != "windows"`), when `YANDEX_MCP_ATTACH_DIR` is unset, `PrepareSavePath` accepts a file path inside `/tmp` in addition to `os.TempDir()` and the allowed home directory scope, while rejecting `/tmp` itself as a save target and rejecting symlinks inside `/tmp` whose resolved target lies outside allowed default paths.
  - Origin: PRM.01.
  - Goal: Attachment saves to `/tmp/...` succeed on Unix even when `TMPDIR` is customized, without weakening containment.
  - Feasibility: Confirmed. `validateAttachmentDirectory` and `isWithinTempDir` resolve symlinks via `resolvePathForContainment` and check containment via `isWithinResolvedRoot`.
- [X] FRQ.02: On Unix systems, when `YANDEX_MCP_ATTACH_DIR` is unset, default allowed-path error summaries list `/tmp` alongside `os.TempDir()`, and list `/tmp` only once when `os.TempDir()` equals `/tmp`.
  - Origin: PRM.01.
  - Goal: Error messages accurately reflect all active default allowed directories without duplication.
  - Feasibility: Confirmed. `formatDefaultAllowedPaths` builds the default allowed-paths summary string.

### Non-Functional Requirements

- [X] NRQ.01: When `YANDEX_MCP_ATTACH_DIR` is explicitly set or when running on Windows, directory containment behavior remains unchanged. Documentation (`README.md`, `docs/tracker-tools.md`) accurately documents the Unix `/tmp` default rule.
  - Origin: PRM.01.
  - Goal: Preserves backward compatibility, explicit allowlist security, and documentation consistency.
  - Feasibility: Confirmed.

## Justification of Requirements

| What does not work now | Requirements that fix it |
|---|---|
| PRM.01: On Unix with `YANDEX_MCP_ATTACH_DIR` unset and `TMPDIR` != `/tmp`, `isWithinTempDir` rejects `/tmp/...` paths and `formatDefaultAllowedPaths` omits `/tmp`. | FRQ.01, FRQ.02, NRQ.01 |

Sufficiency: `FRQ.01` enables `/tmp/...` acceptance with root and symlink safety; `FRQ.02` updates the error summary without duplication; `NRQ.01` preserves explicit allowlists, Windows behavior, and documentation accuracy.

Necessity: Without `FRQ.01`, `/tmp/...` paths fail; without `FRQ.02`, error summaries are inaccurate or duplicated; without `NRQ.01`, existing allowlist/Windows guarantees or documentation could drift.

## Open Questions

No open requirements questions.

## References

- [Problem statement](problem.md): current behavior and the problem boundary.
