//go:build windows

package advisor

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustArgs(path string) json.RawMessage {
	raw, _ := json.Marshal(map[string]string{"path": path})
	return raw
}

func TestWithinRootMixedCaseAndExtendedPaths(t *testing.T) {
	for _, tc := range []struct {
		path, root string
		want       bool
	}{
		{`C:\ScAn\Notes.txt`, `c:\scan`, true},
		{`\\?\C:\ScAn\Notes.txt`, `c:\SCAN`, true},
		{`c:\SCAN`, `\\?\C:\Scan`, true},
		{`\\?\UNC\Host\Share\Scan\Notes.txt`, `\\host\share\scan`, true},
		{`c:\Scan2\Notes.txt`, `\\?\C:\Scan`, false},
		{`D:\Scan\Notes.txt`, `c:\SCAN`, false},
	} {
		if got := withinRoot(tc.path, tc.root); got != tc.want {
			t.Errorf("withinRoot(%q, %q) = %v", tc.path, tc.root, got)
		}
	}
}

func TestReadLongPathAndPrefixedRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), strings.Repeat("folder-", 24), strings.Repeat("deep-", 28))
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ root, path string }{{root, `\\?\` + path}, {`\\?\` + root, path}} {
		env := Environment{Root: tc.root}
		if got, err := env.readText(context.Background(), mustArgs(tc.path)); err != nil || got != "hello" {
			t.Fatalf("long path read = %q, %v", got, err)
		}
	}
}

func TestSensitiveReadGuardsADSLinksHardlinksAndRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secret := filepath.Join(root, ".env")
	plain := filepath.Join(root, "notes.txt")
	outsideSecret := filepath.Join(outside, ".env")
	for path, data := range map[string]string{secret: "TOKEN=inside", plain: "hello", outsideSecret: "TOKEN=outside"} {
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "notes-link.txt")
	if err := os.Symlink(secret, link); err != nil {
		t.Skipf("OS denied symlink creation: %v", err)
	}
	outsideLink := filepath.Join(root, "outside.txt")
	if err := os.Symlink(outsideSecret, outsideLink); err != nil {
		t.Skipf("OS denied symlink creation: %v", err)
	}
	hard := filepath.Join(root, "ordinary-name.txt")
	if err := os.Link(secret, hard); err != nil {
		t.Fatal(err)
	}
	env := &Environment{Root: root}
	for _, path := range []string{secret + ":$DATA", filepath.Join(root, "foo:stream")} {
		if _, err := env.readText(context.Background(), mustArgs(path)); err == nil {
			t.Fatalf("ADS %q was read", path)
		}
	}
	if _, err := env.readText(context.Background(), mustArgs(secret)); !errors.Is(err, errDenied) {
		t.Fatalf("direct sensitive read error = %v, want errDenied", err)
	}
	if _, err := env.readText(context.Background(), mustArgs(link)); !errors.Is(err, errDenied) {
		t.Fatalf("sensitive symlink read error = %v, want errDenied", err)
	}
	for _, deny := range []func(context.Context, string, string) bool{nil, func(context.Context, string, string) bool { return false }} {
		env.Consent = deny
		if _, err := env.readText(context.Background(), mustArgs(hard)); !errors.Is(err, errDenied) || !strings.Contains(err.Error(), "硬链接") {
			t.Fatalf("hardlink read error = %v, want explicit hardlink denial", err)
		}
	}
	if _, err := env.readText(context.Background(), mustArgs(outsideSecret)); err == nil {
		t.Fatal("direct path outside root was read")
	}
	if _, err := env.readText(context.Background(), mustArgs(outsideLink)); err == nil {
		t.Fatal("link resolving outside root was read")
	}
	var asked []string
	env.Consent = func(_ context.Context, path, _ string) bool {
		asked = append(asked, path)
		return true
	}
	if got, err := env.readText(context.Background(), mustArgs(plain)); err != nil || got != "hello" {
		t.Fatalf("legal root read = %q, %v", got, err)
	}
	if got, err := env.readText(context.Background(), mustArgs(link)); err != nil || got != "TOKEN=inside" {
		t.Fatalf("consented sensitive link read = %q, %v", got, err)
	}
	if len(asked) != 1 || !strings.Contains(strings.ToLower(asked[0]), ".env") {
		t.Fatalf("consent did not identify final sensitive path: %v", asked)
	}
	asked = nil
	if _, err := env.fileHead(context.Background(), mustArgs(secret)); err != nil || len(asked) != 1 || asked[0] != secret {
		t.Fatalf("direct sensitive hardlink consent = %v, %v", asked, err)
	}
	asked = nil
	if got, err := env.readText(context.Background(), mustArgs(hard)); err != nil || got != "TOKEN=inside" {
		t.Fatalf("consented hardlink read = %q, %v", got, err)
	}
	if len(asked) != 1 || asked[0] != hard {
		t.Fatalf("hardlink consent = %v", asked)
	}
}
