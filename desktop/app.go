package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/DRAG0NM/Pare/internal/advisor"
	"github.com/DRAG0NM/Pare/internal/model"
	"github.com/DRAG0NM/Pare/internal/scanner"
	"github.com/DRAG0NM/Pare/internal/tree"
)

// gapSampleLimit bounds how many coverage gaps are sent to the UI at once.
const gapSampleLimit = 200

type App struct {
	ctx context.Context

	mu     sync.Mutex
	cancel context.CancelFunc
	tree   *tree.Tree
	report model.ScanReport
	// plan is the latest plan built from report; a new scan discards it.
	plan       *model.Plan
	root       string
	volumeUsed uint64

	// findings collects AI findings since the latest scan.
	findings []advisor.Finding
	// prepared is the last confirmed-for-review execution; Execute runs exactly it.
	prepared  *preparedRun
	executing bool
	// historyFile overrides the cleanup record location (tests).
	historyFile string
	// logFolder overrides the log location (tests).
	logFolder string
	// lang is the interface locale; the AI writes findings in it.
	lang string
	ai   investigation
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.logf("启动 Pare %s · %s · 管理员身份 %v", appVersion, osVersion(), a.Elevated())
}

// NodeView is one row of the directory tree or one treemap cell.
type NodeView struct {
	Path           string `json:"path"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	LogicalSize    uint64 `json:"logicalSize"`
	AllocationSize uint64 `json:"allocationSize"`
	Files          int    `json:"files"`
	Directories    int    `json:"directories"`
	Incomplete     bool   `json:"incomplete"`
	HasChildren    bool   `json:"hasChildren"`
	// Others counts entries folded into this synthetic "others" item.
	Others int `json:"others"`
}

type NodeTree struct {
	NodeView
	Children []*NodeTree `json:"children"`
}

type ScanSummary struct {
	Root             string  `json:"root"`
	Complete         bool    `json:"complete"`
	Cancelled        bool    `json:"cancelled"`
	Error            string  `json:"error"`
	Seconds          float64 `json:"seconds"`
	Entries          int     `json:"entries"`
	Files            int     `json:"files"`
	Directories      int     `json:"directories"`
	LogicalSize      uint64  `json:"logicalSize"`
	AllocationSize   uint64  `json:"allocationSize"`
	UniqueAllocation uint64  `json:"uniqueAllocation"`
	// VolumeUsed is set when root is a whole volume, so the UI can show how much used
	// space the scan could not list (reserved storage, NTFS metadata and the like).
	VolumeUsed uint64            `json:"volumeUsed"`
	GapCount   int               `json:"gapCount"`
	Gaps       []model.ScanError `json:"gaps"`
}

// ChooseFolder opens the system folder picker; it returns "" when the user cancels.
func (a *App) ChooseFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: a.dialogText(map[string]string{
		"zh-CN": "选择要扫描的文件夹", "zh-TW": "選擇要掃描的資料夾", "en": "Choose a folder to scan",
		"ja": "スキャンするフォルダーを選択", "fr": "Choisir un dossier à analyser", "de": "Zu scannenden Ordner wählen",
	})})
}

// StartScan scans root in the background. Progress arrives as "scan:progress" events
// and the result as one "scan:done" event carrying a ScanSummary.
func (a *App) StartScan(root string) error {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	a.mu.Lock()
	if a.cancel != nil {
		a.mu.Unlock()
		return errors.New("a scan is already running")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	a.mu.Unlock()
	a.resetAIState()

	a.logf("开始扫描 %s", absolute)
	go func() {
		started := time.Now()
		backend := scanner.NewWindowsScannerWithOptions(scanner.Options{
			Progress: func(p scanner.Progress) { runtime.EventsEmit(a.ctx, "scan:progress", p) },
		})
		report, scanErr := backend.Scan(ctx, absolute)
		built := tree.Build(absolute, report)

		summary := ScanSummary{
			Root:             absolute,
			Complete:         report.Complete,
			Cancelled:        errors.Is(scanErr, context.Canceled),
			Seconds:          time.Since(started).Seconds(),
			Entries:          len(report.Nodes),
			Files:            built.Root.Files,
			Directories:      built.Root.Directories,
			LogicalSize:      built.Root.LogicalSize,
			AllocationSize:   built.Root.AllocationSize,
			UniqueAllocation: built.UniqueAllocation,
			GapCount:         len(report.Errors),
			Gaps:             report.Errors[:min(len(report.Errors), gapSampleLimit)],
		}
		if scanErr != nil && !summary.Cancelled {
			summary.Error = scanErr.Error()
		}
		if absolute == filepath.VolumeName(absolute)+`\` {
			if total, free, ok := volumeSpace(absolute); ok {
				summary.VolumeUsed = total - free
			}
		}

		a.mu.Lock()
		a.cancel = nil
		if !summary.Cancelled {
			a.tree, a.report, a.plan = built, report, nil
			a.root, a.volumeUsed, a.findings, a.prepared = absolute, summary.VolumeUsed, nil, nil
		}
		a.mu.Unlock()
		cancel()
		a.logf("扫描 %s：%d 项，%.1f 秒，完整 %v，读不到 %d 处，取消 %v，错误 %q", absolute, summary.Entries, summary.Seconds, summary.Complete, summary.GapCount, summary.Cancelled, summary.Error)
		runtime.EventsEmit(a.ctx, "scan:done", summary)
	}()
	return nil
}

func (a *App) resetAIState() {
	a.ai.mu.Lock()
	defer a.ai.mu.Unlock()
	a.ai.generation++
	if a.ai.cancel != nil {
		a.ai.cancel()
	}
	a.ai.cancel = nil
	a.ai.consents = nil
	a.ai.runs = 0
	a.ai.visited = nil
	a.ai.totalSteps = 0
	a.ai.totalTokens = 0
	a.ai.totalElapsed = 0
}

func (a *App) CancelScan() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

// Children lists a directory's entries, largest first. Past limit, the rest are folded
// into one "others" item so huge folders stay responsive.
func (a *App) Children(path string, limit int) ([]NodeView, error) {
	node, err := a.find(path)
	if err != nil {
		return nil, err
	}
	return views(node.Children, limit), nil
}

// Subtree returns path with its descendants down to depth levels, each level trimmed
// like Children. The treemap draws from it.
func (a *App) Subtree(path string, depth, limit int) (*NodeTree, error) {
	node, err := a.find(path)
	if err != nil {
		return nil, err
	}
	return subtree(node, depth, limit), nil
}

// Reveal opens Explorer with path selected.
func (a *App) Reveal(path string) error {
	if _, err := a.find(path); err != nil {
		return err
	}
	return exec.Command("explorer.exe", "/select,", path).Start()
}

func (a *App) find(path string) (*tree.Node, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.tree == nil {
		return nil, errors.New("no scan result yet")
	}
	node := a.tree.Find(path)
	if node == nil {
		return nil, fmt.Errorf("%s is not in the scan result", path)
	}
	return node, nil
}

func view(node *tree.Node) NodeView {
	return NodeView{
		Path:           node.Path,
		Name:           node.Name,
		Kind:           node.Kind,
		LogicalSize:    node.LogicalSize,
		AllocationSize: node.AllocationSize,
		Files:          node.Files,
		Directories:    node.Directories,
		Incomplete:     node.Incomplete,
		HasChildren:    len(node.Children) != 0,
	}
}

func views(children []*tree.Node, limit int) []NodeView {
	if limit <= 0 || limit > len(children) {
		limit = len(children)
	}
	result := make([]NodeView, 0, limit+1)
	for _, child := range children[:limit] {
		result = append(result, view(child))
	}
	if rest := children[limit:]; len(rest) != 0 {
		others := NodeView{Name: fmt.Sprintf("其他 %d 项", len(rest)), Kind: "others", Others: len(rest)}
		for _, child := range rest {
			others.LogicalSize += child.LogicalSize
			others.AllocationSize += child.AllocationSize
			others.Files += child.Files
			others.Incomplete = others.Incomplete || child.Incomplete
		}
		result = append(result, others)
	}
	return result
}

func subtree(node *tree.Node, depth, limit int) *NodeTree {
	result := &NodeTree{NodeView: view(node), Children: []*NodeTree{}}
	if depth <= 0 {
		return result
	}
	shown := node.Children
	if limit > 0 && len(shown) > limit {
		shown = shown[:limit]
	}
	for _, child := range shown {
		result.Children = append(result.Children, subtree(child, depth-1, limit))
	}
	for _, other := range views(node.Children, limit)[len(shown):] {
		result.Children = append(result.Children, &NodeTree{NodeView: other, Children: []*NodeTree{}})
	}
	return result
}
