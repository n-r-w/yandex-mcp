//go:build !windows

package attachments

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/n-r-w/yandex-mcp/internal/domain"
)

// TestPrepareSavePath_UnixDefaultAllowsTmpAndTempDir checks that default Unix policy allows /tmp and os.TempDir().
func TestPrepareSavePath_UnixDefaultAllowsTmpAndTempDir(t *testing.T) {
	// Arrange
	customTempDir := t.TempDir()
	t.Setenv("TMPDIR", customTempDir)

	tmpSubdir, err := os.MkdirTemp("/tmp", "yandex-mcp-policy-test-*")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = os.RemoveAll(tmpSubdir)
	})

	delivery := New([]string{"txt"}, nil, nil)
	tmpSavePath := filepath.Join(tmpSubdir, "report.txt")
	tempDirSavePath := filepath.Join(customTempDir, "report.txt")

	// Act
	gotTmpPath, tmpErr := delivery.PrepareSavePath(t.Context(), domain.ServiceTracker, tmpSavePath, false)
	gotTempDirPath, tempDirErr := delivery.PrepareSavePath(t.Context(), domain.ServiceTracker, tempDirSavePath, false)

	// Assert
	require.NoError(t, tmpErr)
	assert.Equal(t, tmpSavePath, gotTmpPath)
	require.NoError(t, tempDirErr)
	assert.Equal(t, tempDirSavePath, gotTempDirPath)
}

// TestPrepareSavePath_UnixDefaultRejectsTmpRoot verifies that /tmp and TMPDIR roots are rejected as save targets.
func TestPrepareSavePath_UnixDefaultRejectsTmpRoot(t *testing.T) {
	// Arrange
	customTempDir := t.TempDir()
	t.Setenv("TMPDIR", customTempDir)
	delivery := New([]string{"txt"}, nil, nil)

	// Act
	tmpErr := delivery.validateAttachmentDirectory(t.Context(), domain.ServiceTracker, "/tmp")
	customTempErr := delivery.validateAttachmentDirectory(t.Context(), domain.ServiceTracker, customTempDir)

	// Assert
	require.Error(t, tmpErr)
	require.Error(t, customTempErr)
}

// TestPrepareSavePath_UnixDefaultRejectsTmpSymlinkOutsideAllowed verifies that symlinks escaping /tmp are rejected.
func TestPrepareSavePath_UnixDefaultRejectsTmpSymlinkOutsideAllowed(t *testing.T) {
	// Arrange
	t.Setenv("TMPDIR", t.TempDir())

	tmpSubdir, err := os.MkdirTemp("/tmp", "yandex-mcp-policy-test-*")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = os.RemoveAll(tmpSubdir)
	})

	escapeDirLink := filepath.Join(tmpSubdir, "escape")
	if symlinkErr := os.Symlink(string(os.PathSeparator), escapeDirLink); symlinkErr != nil {
		t.Skipf("cannot create symlink: %v", symlinkErr)
	}

	delivery := New([]string{"txt"}, nil, nil)
	savePath := filepath.Join(escapeDirLink, "report.txt")

	// Act
	_, err = delivery.PrepareSavePath(t.Context(), domain.ServiceTracker, savePath, false)

	// Assert
	require.Error(t, err)
}

// TestPrepareSavePath_ExplicitAllowedDirsRejectsTmp verifies that explicit allowlists do not implicitly allow /tmp.
func TestPrepareSavePath_ExplicitAllowedDirsRejectsTmp(t *testing.T) {
	t.Parallel()

	// Arrange
	allowedDir := t.TempDir()
	delivery := New([]string{"txt"}, nil, []string{allowedDir})

	// Act
	_, err := delivery.PrepareSavePath(t.Context(), domain.ServiceTracker, "/tmp/report.txt", false)

	// Assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "save_path must be within allowed directories")
}

// TestFormatDefaultAllowedPaths_Unix verifies default allowed paths formatting with custom and /tmp TMPDIR values.
func TestFormatDefaultAllowedPaths_Unix(t *testing.T) {
	t.Run("includes both os.TempDir and /tmp when TMPDIR differs from /tmp", func(t *testing.T) {
		// Arrange
		customTempDir := t.TempDir()
		t.Setenv("TMPDIR", customTempDir)

		// Act
		got := formatDefaultAllowedPaths("/home/tester")

		// Assert
		assert.Contains(t, got, "or within "+customTempDir+", /tmp")
	})

	t.Run("lists /tmp once when os.TempDir equals /tmp", func(t *testing.T) {
		// Arrange
		t.Setenv("TMPDIR", "/tmp")

		// Act
		got := formatDefaultAllowedPaths("/home/tester")

		// Assert
		assert.Contains(t, got, "/tmp")
		assert.Equal(t, 1, strings.Count(got, "/tmp"))
	})
}
