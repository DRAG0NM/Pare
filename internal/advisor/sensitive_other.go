//go:build !windows

package advisor

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func readResolvedContent(ctx context.Context, e *Environment, path string, n int, reason string, consented bool) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	finalPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if e.Root != "" {
		finalRoot, rootErr := filepath.EvalSymlinks(e.Root)
		if rootErr != nil || !withinRoot(finalPath, finalRoot) {
			return nil, errors.New("resolved path is outside the scanned root")
		}
	}
	if !consented && IsSensitive(finalPath) && (e.Consent == nil || !e.Consent(ctx, finalPath, reason)) {
		return nil, errDenied
	}
	data := make([]byte, n)
	read, readErr := file.Read(data)
	if readErr != nil && !errors.Is(readErr, io.EOF) && read == 0 {
		return nil, readErr
	}
	return data[:read], nil
}

func withinRoot(path, root string) bool {
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	return err == nil && rel != ".." && !filepath.IsAbs(rel) && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
