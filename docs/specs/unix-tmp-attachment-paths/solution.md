# Technical Solution: Allow /tmp for Unix attachment save paths

## Problem Statement

On Unix systems where `TMPDIR` differs from `/tmp` and `YANDEX_MCP_ATTACH_DIR` is unset, `PrepareSavePath` rejected valid `/tmp/...` attachment destinations because `isWithinTempDir` checked only `os.TempDir()`. See the [problem statement](problem.md) and [requirements](requirements.md).

## Proposed Solution

### Default temporary roots helper

Introduce `unixDefaultTempDir = "/tmp"` in `internal/tools/attachments/const.go` and `defaultTempDirs()` in `internal/tools/attachments/policy.go`.

- `defaultTempDirs()` starts with `filepath.Clean(os.TempDir())`.
- When `runtime.GOOS != "windows"` and `filepath.Clean(os.TempDir()) != unixDefaultTempDir`, it appends `unixDefaultTempDir` (`"/tmp"`).
- On Windows, or when `os.TempDir()` is already `"/tmp"`, it returns only the single cleaned `os.TempDir()`.

### Containment and error summary updates

- `isWithinTempDir(resolvedPath string)` iterates over `defaultTempDirs()`. For each root, it resolves the root with `resolvePathForContainment(tempDir)`, returns `false` if `resolvedPath == resolvedRoot` (preserving exact-root rejection for both `os.TempDir()` and `/tmp`), and checks `isWithinResolvedRoot(resolvedPath, resolvedRoot)`.
- `formatDefaultAllowedPaths(homeDir string)` joins `defaultTempDirs()` with `", "`, ensuring `/tmp` appears alongside `os.TempDir()` when they differ and appears once when they match.
- `validateWithinAllowedDirs` (used when `len(s.allowedDirs) > 0`) and `validateWithinHomeDir` are untouched, preserving explicit `YANDEX_MCP_ATTACH_DIR` allowlist behavior and home directory rules.

### Verification

Unit tests in `internal/tools/attachments/policy_unix_test.go` verify:

- With `TMPDIR` set to a custom directory distinct from `/tmp`, `PrepareSavePath` accepts file paths under both `/tmp/...` and `os.TempDir()`.
- `PrepareSavePath` rejects `/tmp` itself as a save target.
- `PrepareSavePath` rejects a symlink inside `/tmp` whose resolved target escapes `/tmp`, `os.TempDir()`, and home directory rules.
- With explicit `allowedDirs` configured without `/tmp`, `PrepareSavePath` rejects `/tmp/...`.
- `formatDefaultAllowedPaths` includes both `os.TempDir()` and `/tmp` when `TMPDIR` differs from `/tmp`, and lists `/tmp` once when `os.TempDir()` equals `/tmp`.

## Overengineering and Overspecification Considerations

Using `defaultTempDirs()` keeps the change localized to `internal/tools/attachments/const.go` and `internal/tools/attachments/policy.go` without altering `Service` configuration, explicit allowlist handling, or Windows behavior.

## Open Questions

None.

## References

- [Tracker tool reference](../../tracker-tools.md): attachment delivery rules.
- [README](../../../README.md): `YANDEX_MCP_ATTACH_DIR` environment variable documentation.
