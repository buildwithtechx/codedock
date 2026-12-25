package pathutil

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// ErrPathEscape is returned when a relative path resolves outside its base directory.
var ErrPathEscape = errors.New("path escapes allowed directory")

// ConfinePath resolves untrustedRel relative to baseDir and guarantees the
// resulting path stays strictly inside baseDir (rejecting absolute paths,
// NUL bytes, and parent directory traversals).
func ConfinePath(baseDir, untrustedRel string) (string, error) {
	if strings.ContainsRune(untrustedRel, '\x00') || strings.ContainsRune(baseDir, '\x00') {
		return "", fmt.Errorf("%w: NUL byte not allowed", ErrPathEscape)
	}
	if filepath.IsAbs(untrustedRel) || strings.HasPrefix(untrustedRel, "/") || strings.HasPrefix(untrustedRel, "\\") {
		return "", fmt.Errorf("%w: absolute path not allowed", ErrPathEscape)
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	cleanBase := filepath.Clean(absBase)
	target := filepath.Clean(filepath.Join(cleanBase, filepath.FromSlash(untrustedRel)))
	if target == cleanBase {
		return target, nil
	}
	rel, err := filepath.Rel(cleanBase, target)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q", ErrPathEscape, untrustedRel)
	}
	return target, nil
}
