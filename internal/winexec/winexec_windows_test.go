//go:build windows

package winexec

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestWinexecHelper(t *testing.T) {
	pidFile := os.Getenv("PARE_WINEXEC_PID_FILE")
	if pidFile == "" {
		return
	}
	child := exec.Command("cmd.exe", "/d", "/c", "ping.exe -t 127.0.0.1")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pidFile, []byte(fmt.Sprint(child.Process.Pid)), 0o600); err != nil {
		_ = child.Process.Kill()
		t.Fatal(err)
	}
	_ = child.Wait()
}

func waitProcessGone(t *testing.T, pid uint32) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) || errors.Is(err, windows.ERROR_NOT_FOUND) {
			return
		}
		if err == nil {
			state, waitErr := windows.WaitForSingleObject(h, 0)
			windows.CloseHandle(h)
			if waitErr == nil && state == windows.WAIT_OBJECT_0 {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("child process %d is still alive", pid)
}

func TestShortCommandsKeepExitStatus(t *testing.T) {
	for i := 0; i < 20; i++ {
		if out, err := Run(context.Background(), []string{"cmd.exe", "/c", "exit", "0"}); err != nil {
			t.Fatalf("Run iteration %d: %q, %v", i, out, err)
		}
		if out, err := RunShell(context.Background(), "exit 0", true); err != nil {
			t.Fatalf("RunShell iteration %d: %q, %v", i, out, err)
		}
	}
	_, err := Run(context.Background(), []string{"cmd.exe", "/c", "exit", "7"})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("expected exit status 7, got %v", err)
	}
}

func TestRunWithJobAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cmd := exec.Command("cmd.exe", "/c", "exit", "0")
	if err := runWithJob(ctx, cmd); !errors.Is(err, context.Canceled) || cmd.Process != nil {
		t.Fatalf("canceled command started: process=%v, err=%v", cmd.Process, err)
	}
}

func TestRunAndRunShellCancelKillProcessTree(t *testing.T) {
	testExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	run := func(ctx context.Context) (string, error) {
		return Run(ctx, []string{testExe, "-test.run=TestWinexecHelper", "-test.v"})
	}
	// Use a cancellation-aware wrapper so the helper is already running before cancel.
	for _, tc := range []struct {
		name string
		run  func(context.Context) (string, error)
	}{
		{name: "Run", run: run},
		{name: "RunShell", run: func(ctx context.Context) (string, error) {
			return RunShell(ctx, testExe+" -test.run=TestWinexecHelper -test.v", true)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			pidFile := filepath.Join(t.TempDir(), "child.pid")
			t.Setenv("PARE_WINEXEC_PID_FILE", pidFile)
			done := make(chan error, 1)
			go func() { _, err := tc.run(ctx); done <- err }()
			var pidText []byte
			for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
				pidText, _ = os.ReadFile(pidFile)
				if len(pidText) > 0 {
					break
				}
				time.Sleep(25 * time.Millisecond)
			}
			if len(pidText) == 0 {
				t.Fatal("helper did not report child PID")
			}
			var pid uint32
			if _, err := fmt.Sscanf(string(pidText), "%d", &pid); err != nil {
				t.Fatal(err)
			}
			cancel()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("command did not return after cancellation")
			}
			waitProcessGone(t, pid)
		})
	}
}

func TestRunAndRunShellTimeoutKillProcessTree(t *testing.T) {
	testExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		run  func(context.Context) (string, error)
	}{
		{name: "Run", run: func(ctx context.Context) (string, error) {
			return Run(ctx, []string{testExe, "-test.run=TestWinexecHelper", "-test.v"})
		}},
		{name: "RunShell", run: func(ctx context.Context) (string, error) {
			return RunShell(ctx, testExe+" -test.run=TestWinexecHelper -test.v", true)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pidFile := filepath.Join(t.TempDir(), "child.pid")
			t.Setenv("PARE_WINEXEC_PID_FILE", pidFile)
			ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
			defer cancel()
			_, err := tc.run(ctx)
			if err == nil || ctx.Err() == nil {
				t.Fatalf("timeout run error=%v ctx=%v", err, ctx.Err())
			}
			pidText, readErr := os.ReadFile(pidFile)
			if readErr != nil {
				t.Fatal(readErr)
			}
			var pid uint32
			if _, err := fmt.Sscanf(string(pidText), "%d", &pid); err != nil {
				t.Fatal(err)
			}
			waitProcessGone(t, pid)
		})
	}
}

// Full paths, so a whoami from Git or MSYS on PATH cannot stand in for the system one.
const (
	whoami = `"%SystemRoot%\System32\whoami.exe" /groups`
	// net session only works for administrators.
	adminOnly = `"%SystemRoot%\System32\net.exe" session`
)

// An AI-written command must not keep Pare's administrator rights unless the user
// allowed it for that command.
func TestRunShellDropsElevation(t *testing.T) {
	if !elevated() {
		t.Skip("needs an elevated test process")
	}
	output, err := RunShell(context.Background(), whoami, false)
	if err != nil {
		t.Fatalf("RunShell: %v\n%s", err, output)
	}
	if !strings.Contains(output, "S-1-16-8192") || strings.Contains(output, "S-1-16-12288") {
		t.Errorf("command did not run at medium integrity:\n%s", output)
	}
	if output, err := RunShell(context.Background(), adminOnly, false); err == nil {
		t.Errorf("an admin-only command succeeded without consent:\n%s", output)
	}
	if output, err := RunShell(context.Background(), adminOnly, true); err != nil {
		t.Errorf("an admin-only command failed although admin was allowed: %v\n%s", err, output)
	}
}
