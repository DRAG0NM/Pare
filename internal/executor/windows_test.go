//go:build windows

package executor

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/DRAG0NM/Pare/internal/model"
	"github.com/DRAG0NM/Pare/internal/plan"
	"github.com/DRAG0NM/Pare/internal/probes"
	"github.com/DRAG0NM/Pare/internal/rules"
	"github.com/DRAG0NM/Pare/internal/scanner"
)

func makeJunction(t *testing.T, link, target string) {
	t.Helper()
	output, err := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", link, target).CombinedOutput()
	if err != nil {
		if strings.Contains(strings.ToLower(string(output)), "privilege") || strings.Contains(strings.ToLower(string(output)), "access is denied") {
			t.Skipf("OS denied junction creation: %s", strings.TrimSpace(string(output)))
		}
		t.Fatalf("mklink /J %s -> %s: %v (%s)", link, target, err, strings.TrimSpace(string(output)))
	}
}

func fileIDForTest(t *testing.T, path string) fileInfo {
	t.Helper()
	file, err := openLocked(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := file.Info()
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestCheckManifestPathRequiresDirectRealBatch(t *testing.T) {
	root := t.TempDir()
	roots := []string{root}
	batch := filepath.Join(root, "batch")
	manifest := filepath.Join(batch, ManifestName)
	deep := filepath.Join(batch, "files", "nested", ManifestName)
	outside := filepath.Join(t.TempDir(), ManifestName)
	for _, path := range []string{manifest, deep, outside, filepath.Join(root, ManifestName)} {
		write(t, path, "{}")
	}
	if err := CheckManifestPath(manifest, []string{strings.ToUpper(root)}); err != nil {
		t.Fatalf("valid batch rejected: %v", err)
	}
	junction := filepath.Join(root, "junction")
	makeJunction(t, junction, filepath.Dir(outside))
	link := filepath.Join(root, "link", ManifestName)
	if err := os.Mkdir(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		outside, deep, filepath.Join(root, ManifestName), manifest + ":stream", link,
		filepath.Join(junction, ManifestName), batch + `\..\batch\manifest.json`,
		filepath.Join(root, "batch:stream", ManifestName), filepath.Join(batch, "missing.json"),
	} {
		if err := CheckManifestPath(path, roots); err == nil {
			t.Errorf("accepted manifest %q", path)
		}
	}
	for _, path := range []string{manifest, deep, outside} {
		if data, err := os.ReadFile(path); err != nil || string(data) != "{}" {
			t.Errorf("manifest %q changed: %q, %v", path, data, err)
		}
	}
}

func TestUndoRejectsInvalidSourcesAndProtectedDestination(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	batch := filepath.Join(base, "batch")
	files := filepath.Join(batch, "files")
	inside := filepath.Join(files, "keep.txt")
	sibling := filepath.Join(batch, "files2", "keep.txt")
	write(t, inside, "keep")
	write(t, sibling, "keep")
	junction := filepath.Join(files, "link")
	makeJunction(t, junction, filepath.Dir(sibling))
	dest := filepath.Join(base, "restored.txt")
	manifest := filepath.Join(batch, ManifestName)
	for _, tc := range []struct{ source, original, reason string }{
		{sibling, dest, "not inside"},
		{files, dest, "not inside"},
		{inside + ":stream", dest, "not inside"},
		{files + `\..\files\keep.txt`, dest, "not inside"},
		{filepath.Join(junction, "keep.txt"), dest, "reparse"},
		{junction, dest, "reparse"},
		{inside, "restored.txt", "protected location"},
	} {
		id := fileIDForTest(t, strings.TrimSuffix(tc.source, ":stream")).FileID
		item := model.ExecutionItem{OriginalPath: tc.original, QuarantinePath: tc.source, FileID: id, State: model.StateQuarantined}
		if err := writeManifest(manifest, &model.Execution{Schema: model.ExecutionSchema, Items: []model.ExecutionItem{item}}); err != nil {
			t.Fatal(err)
		}
		result, err := Undo(context.Background(), manifest, time.Now())
		if err != nil || result.Items[0].State != item.State || !strings.Contains(result.Items[0].Detail, tc.reason) {
			t.Fatalf("Undo(%q -> %q) = %+v, %v", tc.source, tc.original, result.Items, err)
		}
		assertRecordedRefusal(t, manifest, result.Items[0])
		if _, err := os.Lstat(dest); !os.IsNotExist(err) {
			t.Fatalf("unexpected restore destination: %v", err)
		}
	}
	for _, path := range []string{inside, sibling} {
		if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
			t.Fatalf("source %q disturbed: %q, %v", path, data, err)
		}
	}
}

func assertRecordedRefusal(t *testing.T, manifest string, item model.ExecutionItem) {
	t.Helper()
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	var saved model.Execution
	if err := json.Unmarshal(data, &saved); err != nil || len(saved.Items) != 1 {
		t.Fatalf("saved manifest = %s, %v", data, err)
	}
	got := saved.Items[0]
	if got.State != item.State || got.QuarantinePath != item.QuarantinePath || got.Detail == "" || got.Detail != item.Detail {
		t.Fatalf("saved refusal = %+v, want %+v", got, item)
	}
}

// buildPlan writes old files under the test's temporary directory, which lies inside the
// user Temp directory that the built-in user-temp rule covers, and plans them for real.
func buildPlan(t *testing.T, names ...string) (string, model.Plan) {
	t.Helper()
	root := t.TempDir()
	old := time.Now().Add(-30 * 24 * time.Hour)
	for _, name := range names {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("content of "+name), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	scan, err := scanner.NewWindowsScanner().Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	result, err := plan.Build(context.Background(), scan, rules.Builtin(), probes.NewWindowsProber(), time.Now(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if result.Totals.Executable != len(names) {
		t.Fatalf("executable = %d, want %d; is the test temp dir outside AppData\\Local\\Temp? %#v", result.Totals.Executable, len(names), result.Items)
	}
	return root, result
}

func states(execution model.Execution) map[string]model.ExecutionState {
	result := map[string]model.ExecutionState{}
	for _, item := range execution.Items {
		result[filepath.Base(item.OriginalPath)] = item.State
	}
	return result
}

func TestApplyAndUndo(t *testing.T) {
	root, reviewed := buildPlan(t, "a.tmp", "b.tmp", "changed.tmp", "locked.tmp")
	quarantineRoot := filepath.Join(t.TempDir(), "quarantine")

	if _, _, err := Apply(context.Background(), reviewed, nil, "sha256:wrong", quarantineRoot, time.Now()); !errors.Is(err, ErrUnconfirmed) {
		t.Fatalf("Apply(wrong digest) = %v, want ErrUnconfirmed", err)
	}
	if _, err := os.Stat(quarantineRoot); !os.IsNotExist(err) {
		t.Fatalf("unconfirmed apply created %s", quarantineRoot)
	}

	if err := os.WriteFile(filepath.Join(root, "changed.tmp"), []byte("edited after review"), 0o600); err != nil {
		t.Fatal(err)
	}
	pointer, _ := windows.UTF16PtrFromString(filepath.Join(root, "locked.tmp"))
	handle, err := windows.CreateFile(pointer, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	execution, manifest, err := Apply(context.Background(), reviewed, nil, reviewed.Digest, quarantineRoot, time.Now())
	windows.CloseHandle(handle)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]model.ExecutionState{
		"a.tmp": model.StateQuarantined, "b.tmp": model.StateQuarantined,
		"changed.tmp": model.StateSkipped, "locked.tmp": model.StateSkipped,
	}
	for name, state := range want {
		if states(execution)[name] != state {
			t.Errorf("%s state = %s, want %s (%#v)", name, states(execution)[name], state, execution.Items)
		}
	}
	for _, item := range execution.Items {
		_, original := os.Stat(item.OriginalPath)
		_, quarantined := os.Stat(item.QuarantinePath)
		if moved := item.State == model.StateQuarantined; (original == nil) == moved || (quarantined == nil) != moved {
			t.Errorf("%s: original exists=%v quarantined exists=%v for state %s", item.OriginalPath, original == nil, quarantined == nil, item.State)
		}
	}
	var saved model.Execution
	data, _ := os.ReadFile(manifest)
	if err := json.Unmarshal(data, &saved); err != nil || saved.Count(model.StateQuarantined) != 2 {
		t.Fatalf("manifest = %s, %v", data, err)
	}

	// An occupied original path must never be overwritten.
	occupant := filepath.Join(root, "b.tmp")
	if err := os.WriteFile(occupant, []byte("new file"), 0o600); err != nil {
		t.Fatal(err)
	}
	restored, err := Undo(context.Background(), manifest, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got := states(restored); got["a.tmp"] != model.StateRestored || got["b.tmp"] != model.StateConflict {
		t.Fatalf("undo states = %v", got)
	}
	if data, _ := os.ReadFile(occupant); string(data) != "new file" {
		t.Fatalf("occupant overwritten: %q", data)
	}
	if data, _ := os.ReadFile(filepath.Join(root, "a.tmp")); string(data) != "content of a.tmp" {
		t.Fatalf("restored content = %q", data)
	}

	if err := os.Remove(occupant); err != nil {
		t.Fatal(err)
	}
	restored, err = Undo(context.Background(), manifest, time.Now())
	if err != nil || states(restored)["b.tmp"] != model.StateRestored {
		t.Fatalf("second undo = %v, %v", states(restored), err)
	}
	if data, _ := os.ReadFile(occupant); string(data) != "content of b.tmp" {
		t.Fatalf("b.tmp content = %q", data)
	}
}

func TestApplyRejectsInvalidPlans(t *testing.T) {
	_, reviewed := buildPlan(t, "a.tmp")
	quarantineRoot := filepath.Join(t.TempDir(), "quarantine")

	tampered := reviewed
	tampered.Items = append([]model.PlanItem(nil), reviewed.Items...)
	tampered.Items[0].Path = `C:\Windows\System32\kernel32.dll`
	if _, _, err := Apply(context.Background(), tampered, nil, reviewed.Digest, quarantineRoot, time.Now()); !errors.Is(err, plan.ErrTampered) {
		t.Errorf("Apply(tampered) = %v, want ErrTampered", err)
	}
	if _, _, err := Apply(context.Background(), reviewed, nil, reviewed.Digest, quarantineRoot, time.Now().Add(2*time.Hour)); !errors.Is(err, plan.ErrExpired) {
		t.Errorf("Apply(expired) = %v, want ErrExpired", err)
	}
	if _, err := os.Stat(quarantineRoot); !os.IsNotExist(err) {
		t.Fatalf("rejected plan created %s", quarantineRoot)
	}
}

func TestUndoTreatsUnmovedIntentAsSkipped(t *testing.T) {
	directory := t.TempDir()
	original := filepath.Join(directory, "still-here.tmp")
	if err := os.WriteFile(original, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(directory, ManifestName)
	crashed := model.Execution{Schema: model.ExecutionSchema, Items: []model.ExecutionItem{{
		OriginalPath: original, QuarantinePath: filepath.Join(directory, "files", "000000-still-here.tmp"), State: model.StateIntent,
	}}}
	if err := writeManifest(manifest, &crashed); err != nil {
		t.Fatal(err)
	}
	result, err := Undo(context.Background(), manifest, time.Now())
	if err != nil || result.Items[0].State != model.StateSkipped {
		t.Fatalf("undo of unmoved intent = %#v, %v", result.Items, err)
	}
	if _, err := os.Stat(original); err != nil {
		t.Fatalf("original file disturbed: %v", err)
	}
}

func TestApplyMovesOnlySelectedItemsAndRejectsDuplicateSelection(t *testing.T) {
	root, reviewed := buildPlan(t, "a.tmp", "b.tmp")
	quarantineRoot := filepath.Join(t.TempDir(), "quarantine")
	a, b := filepath.Join(root, "a.tmp"), filepath.Join(root, "b.tmp")

	for _, selection := range [][]string{{a, `C:\Windows\notepad.exe`}, {a, a}} {
		if _, _, err := Apply(context.Background(), reviewed, selection, reviewed.Digest, quarantineRoot, time.Now()); !errors.Is(err, ErrNotExecutable) {
			t.Errorf("Apply(%v) = %v, want ErrNotExecutable", selection, err)
		}
	}
	if _, err := os.Stat(quarantineRoot); !os.IsNotExist(err) {
		t.Fatalf("rejected selection created %s", quarantineRoot)
	}

	execution, _, err := Apply(context.Background(), reviewed, []string{b}, reviewed.Digest, quarantineRoot, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(execution.Items) != 1 || execution.Items[0].OriginalPath != b || execution.Items[0].State != model.StateQuarantined {
		t.Fatalf("execution = %#v, want only b.tmp quarantined", execution.Items)
	}
	if _, err := os.Stat(a); err != nil {
		t.Fatalf("unselected a.tmp moved: %v", err)
	}
}

func TestApplyRejectsReparseQuarantineRootWithoutCreatingDirectories(t *testing.T) {
	_, reviewed := buildPlan(t, "root.tmp")
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "junction-root")
	makeJunction(t, link, target)
	root := filepath.Join(link, "new", "quarantine")
	if _, _, err := Apply(context.Background(), reviewed, nil, reviewed.Digest, root, time.Now()); err == nil {
		t.Fatal("Apply accepted a quarantine root through a junction")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("reparse quarantine root was created: %v", err)
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 0 {
		t.Fatalf("junction target changed: %v, entries=%v", err, entries)
	}
}

func TestUndoRejectsReparseAncestorBeforeCreatingParents(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "junction-parent")
	makeJunction(t, link, target)
	quarantine := filepath.Join(base, "q", "files")
	if err := os.MkdirAll(quarantine, 0o700); err != nil {
		t.Fatal(err)
	}
	quarantined := filepath.Join(quarantine, "item.tmp")
	if err := os.WriteFile(quarantined, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(link, "missing", "item.tmp")
	info := fileIDForTest(t, quarantined)
	manifest := filepath.Join(base, "q", ManifestName)
	execution := model.Execution{Schema: model.ExecutionSchema, Items: []model.ExecutionItem{{OriginalPath: original, QuarantinePath: quarantined, FileID: info.FileID, State: model.StateQuarantined}}}
	if err := writeManifest(manifest, &execution); err != nil {
		t.Fatal(err)
	}
	result, err := Undo(context.Background(), manifest, time.Now())
	if err != nil || result.Items[0].State != model.StateQuarantined {
		t.Fatalf("Undo junction ancestor = %#v, %v", result.Items, err)
	}
	if _, err := os.Stat(filepath.Join(target, "missing")); !os.IsNotExist(err) {
		t.Fatalf("Undo created through junction: %v", err)
	}
}

func TestUndoCreatesLegalMissingParents(t *testing.T) {
	base := t.TempDir()
	quarantine := filepath.Join(base, "q", "files")
	if err := os.MkdirAll(quarantine, 0o700); err != nil {
		t.Fatal(err)
	}
	quarantined := filepath.Join(quarantine, "item.tmp")
	if err := os.WriteFile(quarantined, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(base, "one", "two", "three", "item.tmp")
	info := fileIDForTest(t, quarantined)
	manifest := filepath.Join(base, "q", ManifestName)
	execution := model.Execution{Schema: model.ExecutionSchema, Items: []model.ExecutionItem{{OriginalPath: original, QuarantinePath: quarantined, FileID: info.FileID, State: model.StateQuarantined}}}
	if err := writeManifest(manifest, &execution); err != nil {
		t.Fatal(err)
	}
	result, err := Undo(context.Background(), manifest, time.Now())
	if err != nil || result.Items[0].State != model.StateRestored {
		t.Fatalf("Undo legal missing parents = %#v, %v", result.Items, err)
	}
	if data, err := os.ReadFile(original); err != nil || string(data) != "x" {
		t.Fatalf("restored content = %q, %v", data, err)
	}
}
