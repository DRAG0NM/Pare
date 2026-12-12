//go:build windows

package advisor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"

	"github.com/DRAG0NM/Pare/internal/scanner"
)

func readResolvedContent(ctx context.Context, e *Environment, path string, n int, reason string, consented bool) ([]byte, error) {
	apiPath, err := scanner.WindowsPath(path)
	if err != nil {
		return nil, err
	}
	pointer, err := windows.UTF16PtrFromString(apiPath)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(pointer, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return nil, err
	}
	defer func() {
		if h != windows.InvalidHandle {
			windows.CloseHandle(h)
		}
	}()
	info, err := fileInformation(h)
	if err != nil {
		return nil, err
	}
	finalPath, err := finalPathForHandle(h)
	if err != nil {
		return nil, err
	}
	if e.Root != "" {
		finalRoot, rootErr := finalPathForPath(e.Root)
		if rootErr != nil || !withinRoot(finalPath, finalRoot) {
			if rootErr != nil {
				return nil, rootErr
			}
			return nil, errors.New("resolved path is outside the scanned root")
		}
	}
	if !consented && IsSensitive(finalPath) {
		if e.Consent == nil || !e.Consent(ctx, finalPath, reason) {
			return nil, errDenied
		}
		consented = true
	}
	if !consented && info.NumberOfLinks > 1 {
		if e.Consent == nil || !e.Consent(ctx, path, "文件有多个硬链接，需确认读取同一文件的全部别名") {
			return nil, fmt.Errorf("文件有多个硬链接，拒绝读取：%w", errDenied)
		}
	}
	file := os.NewFile(uintptr(h), path)
	// os.File owns the handle after NewFile; prevent the deferred CloseHandle from
	// closing it twice and let the File close it on return.
	h = windows.InvalidHandle
	defer file.Close()
	data := make([]byte, n)
	read, readErr := file.Read(data)
	if readErr != nil && !errors.Is(readErr, io.EOF) && read == 0 {
		return nil, readErr
	}
	return data[:read], nil
}

func fileInformation(h windows.Handle) (windows.ByHandleFileInformation, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return info, err
	}
	return info, nil
}

func finalPathForPath(path string) (string, error) {
	apiPath, err := scanner.WindowsPath(path)
	if err != nil {
		return "", err
	}
	p, err := windows.UTF16PtrFromString(apiPath)
	if err != nil {
		return "", err
	}
	h, err := windows.CreateFile(p, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(h)
	return finalPathForHandle(h)
}

func finalPathForHandle(h windows.Handle) (string, error) {
	buffer := make([]uint16, 256)
	for {
		n, err := windows.GetFinalPathNameByHandle(h, &buffer[0], uint32(len(buffer)), 0)
		if err != nil {
			return "", err
		}
		if n < uint32(len(buffer)) {
			return normalizeFinalPath(windows.UTF16ToString(buffer[:n])), nil
		}
		buffer = make([]uint16, n+1)
	}
}

func normalizeFinalPath(path string) string {
	if rest, ok := strings.CutPrefix(path, `\\?\`); ok {
		path = rest
		if len(path) >= 4 && strings.EqualFold(path[:4], `UNC\`) {
			path = `\\` + path[4:]
		}
	}
	return filepath.Clean(path)
}

func withinRoot(path, root string) bool {
	path = strings.ToLower(normalizeFinalPath(path))
	root = strings.ToLower(normalizeFinalPath(root))
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
