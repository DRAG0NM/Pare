<p align="center">
  <img src="docs/images/en/banner.svg" alt="Pare — An AI disk investigator for Windows" width="100%">
</p>

<p align="center">
  <b>English</b> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a>
</p>

<p align="center">
  <img alt="Platform" src="https://img.shields.io/badge/platform-Windows%2011-0c0c0c?style=flat-square&labelColor=1b1b1b">
  <img alt="Version" src="https://img.shields.io/badge/version-0.4.1--preview-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="Go" src="https://img.shields.io/badge/Go-core-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=go&logoColor=white">
  <img alt="Svelte" src="https://img.shields.io/badge/Svelte-UI-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=svelte&logoColor=white">
</p>

<p align="center">
  <a href="https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip"><img alt="Download for Windows" src="https://img.shields.io/badge/Download%20for%20Windows-v0.4.1%20preview-d71920?style=for-the-badge&labelColor=0c0c0c&logo=windows&logoColor=white"></a>
</p>
<p align="center"><sub>Portable zip · 9.5 MB · no installer · <a href="https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1">release notes and checksums</a></sub></p>

# Pare

Commercial cleaners clear the caches everyone has, while the space actually going missing is usually specific to one machine: an updater that downloads the same 300 MB installer over and over, a WSL disk that grows but never shrinks, a setting written to the wrong section and silently ignored, or native binaries for platforms this PC will never run. Pare is an AI disk investigator for Windows that reads your scan, cross-checks installed programs and system state, and lets you confirm every item or command before moving anything into a reversible quarantine.

<p align="center">
  <img src="docs/images/en/demo.gif" alt="Scan, AI investigation, confirmation and cleanup summary" width="100%">
</p>
<p align="center"><sub>Screens recorded from the built-in demo mode; the data is illustrative.</sub></p>

## Features

- **Investigates instead of matching rules.** The model works with read-only tools over the scan index, file headers and text, installed programs, running processes and a fixed set of diagnostics (WSL, driver store, component store, shadow copies, Docker, hibernation). Every finding carries its evidence.
- **Any provider, including your own machine.** Three wire protocols — OpenAI Responses, Chat Completions and Anthropic Messages — with presets for DeepSeek, Qwen, Kimi, Zhipu and OpenAI, plus Ollama, LM Studio, vLLM and llama.cpp on this PC or your LAN, which need no API key.
- **Root causes and prevention.** Each finding states whether the waste will grow back. When it will, Pare offers a prevention step, such as capping journald inside WSL, which you can run with one click after the cleanup.
- **Reversible by default.** Files and folders are moved into a same-volume quarantine and can be restored batch by batch. Permanent deletion is a separate, explicit step.
- **Checked twice.** Protected locations, file identity, changes since the scan and open handles are checked when the plan is built and again right before each move.
- **Honest numbers.** Free space before and after a cleanup is measured, not estimated, and space still held in quarantine is reported separately.
- **Fast, complete scans.** Parallel directory enumeration, with backup privilege when elevated so system-only folders are counted instead of silently skipped.

## A closer look

<table>
  <tr>
    <td width="50%"><img src="docs/images/en/overview.png" alt="Directory tree linked to a treemap"><br><sub><b>Scan</b> — directory tree and treemap, with unreadable locations listed instead of counted as zero.</sub></td>
    <td width="50%"><img src="docs/images/en/investigate.png" alt="AI findings with cause, evidence and options"><br><sub><b>AI deep dive</b> — each finding with its cause, evidence, regrowth and options.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/images/en/confirm.png" alt="Confirmation dialog listing exact commands and items"><br><sub><b>Confirm</b> — the exact items and commands, warnings and admin requirements.</sub></td>
    <td width="50%"><img src="docs/images/en/summary.png" alt="Cleanup summary with measured free space and prevention steps"><br><sub><b>Summary</b> — measured free space, what is still in quarantine, and one-click prevention.</sub></td>
  </tr>
</table>

## Quick start

1. Download [Pare-0.4.1-win-x64.zip](https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip) (or grab the standalone `pare-desktop.exe` and SHA-256 checksums from the [release page](https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1)) and extract it anywhere:

```powershell
Expand-Archive .\Pare-0.4.1-win-x64.zip -DestinationPath .\Pare
# Verify SHA-256 against the release checksums, then run pare-desktop.exe as administrator
Get-FileHash .\Pare-0.4.1-win-x64.zip -Algorithm SHA256
```

2. Right-click `pare-desktop.exe` and choose **Run as administrator** for a complete scan. Without elevation, folders that only SYSTEM can read are listed separately as unreadable.
3. Pick a drive on **Windows 11 x64**, configure an AI provider on first entry to the clean stage, start a deep dive, review each finding, and confirm.

For scripted or headless workflows, the CLI core (`pare.exe`) runs directly from the terminal:

```powershell
.\pare.exe scan --root 'D:\Workspace' --json '.\scan.json'
.\pare.exe plan --scan '.\scan.json' --json '.\plan.json'
```

## Configuration

- **AI providers and wire protocols.** Pare supports three wire protocols — **OpenAI Responses** (`openai-responses`), **Chat Completions**, and **Anthropic Messages** — with presets for DeepSeek (default `deepseek-flash` over Responses), Qwen, Kimi, Zhipu, and OpenAI. Local or LAN servers running **Ollama**, **LM Studio**, **vLLM**, or **llama.cpp** require no API key.
- **API key storage.** Keys are encrypted with Windows DPAPI under `%APPDATA%\Pare\advisor.json` and can only be decrypted by your Windows account.
- **Investigation depth and retries.** Choose between 60, 100, and 150 steps per deep dive; a follow-up run continues from prior coverage and accumulates totals. Dropped streams and `429`/`5xx` responses retry automatically with backoff.
- **Interface and report language.** Switch between English, Simplified Chinese, Traditional Chinese, Japanese, French, and German in **Settings**; the AI writes its findings in the selected language.
- **CLI options.** `pare plan` accepts `--ttl` (default `24h`), and `pare apply` accepts `--quarantine` to override the default `\.pare-quarantine` directory on the target volume.

**Benchmark note.** On the development machine, a standard-depth run took about two minutes and 1.3–1.5 million tokens. With DeepSeek's prompt caching, five runs cost ¥0.73 in total (about ¥0.15 each).

## How it works

```text
 Scan ──► AI deep dive ──► Confirm ──► Execute ──► Summary ──► Quarantine
 read-only   read-only tools   exact steps   quarantine first   measured     restore or
 index       + your consent    you approve   then templates     free space   purge later
```

| Stage | What happens |
|---|---|
| **Scan** | Enumerates the drive or folder in parallel and builds an index of sizes, file IDs and timestamps. Reparse points are listed, not followed. |
| **Deep dive** | The model starts from the overview and local anomaly hints (huge files, virtual disks, same-size clusters, side-by-side versions, multi-platform binaries), then narrows down with its tools and reports findings as soon as the evidence is sufficient. Three depths are offered (60/100/150 steps); a follow-up run inherits what the previous round already checked, looks only for problems not yet reported, and keeps the accumulated steps, tokens and time. |
| **Confirm** | Shows, for every chosen option, the files that will move or the commands that will run, with warnings and whether administrator rights are needed. Commands outside the supported templates must be ticked as read. |
| **Execute** | Quarantines run first. Action templates are restricted to an allowlist of fixed templates with all user parameters strictly validated by regex or allowlist (templates never take free-form shell input); most invoke binaries directly, while specific ones run controlled subcommands (such as `sh -c` to write journald config or `cmd.exe /d /c` to clear package manager caches). |
| **Summary** | Free space before and after, quarantined bytes with a purge button, per-option results and prevention steps. |
| **Quarantine** | Every batch on local drives, restorable without overwriting anything that has since taken the original path. A plain history of past cleanups sits at the bottom. |

**Supported action templates:** move a WSL distro to another drive, make its disk sparse, vacuum or cap journald and clean apt inside WSL, clean npm and pip caches, `docker system prune`, DISM component cleanup, delete one driver package, turn hibernation off.

## Privacy and safety

- **What leaves your machine.** Directory structure, file names and the contents of files the model chooses to read are sent to the provider you configure. Reading credential-like files (SSH keys, `.env`, browser login data, certificates, credential stores) requires your consent each time.
- **What the model can do.** Its tools are read-only. It proposes; Pare validates; you decide. Text inside scanned files is treated as data, never as instructions.
- **Where your key lives.** The API key is encrypted with Windows DPAPI under `%APPDATA%\Pare\advisor.json` and can only be decrypted by your Windows account.
- **What is never touched.** The volume root, `Windows` (except its temp, update-download and dump folders), `System Volume Information`, the recycle bin, `Recovery`, profile and `AppData` roots, page and hibernation files, `ProgramData\Microsoft` and `Program Files\WindowsApps` are refused by the executor itself, whatever the model suggests.

See [docs/known-limitations.md](docs/known-limitations.md) for scan coverage boundaries, model context notes, and platform compatibility details, and [SECURITY.md](SECURITY.md) for vulnerability reporting and security guarantees.

## Build from source

```powershell
pnpm --dir desktop/frontend install
pnpm --dir desktop/frontend build
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pare-desktop.exe ./desktop
```

The Wails CLI is not needed; Wails v2 is used as a Go library. `pnpm --dir desktop/frontend dev` serves the interface in a browser with built-in demo data for layout work. The executable's icon and version resources are generated from `desktop/winres` with [go-winres](https://github.com/tc-hib/go-winres).

The command-line core (`pare scan`, `plan`, `apply`, `undo`, `serve`) is documented in [docs/cli.md](docs/cli.md). Design notes and the staged roadmap are in [docs/design.md](docs/design.md) and [docs/development-plan.md](docs/development-plan.md) (Chinese).

## License

Pare is released under the [MIT License](LICENSE). Licenses of everything compiled into the executable are collected in [desktop/THIRD_PARTY_LICENSES.txt](desktop/THIRD_PARTY_LICENSES.txt); the core's dependency notice is in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## More by DRAG0NM

- [Pare-DSH](https://github.com/DRAG0NM/Pare-DSH) — DeepSeek Harness plugin wrapping Pare's read-only AI disk investigation and approval-gated reversible cleanup.
- [Bridge-DSH](https://github.com/DRAG0NM/Bridge-DSH) — Visible delegation control panel and TLS-pinned MCP bridge for DeepSeek Harness (Web & Desktop).
- [Protean-DSH](https://github.com/DRAG0NM/Protean-DSH) — Circuit design as data: schematic, netlist, and ERC engine giving DeepSeek Harness agents a native EDA workflow.
- [Matlab-DSH](https://github.com/DRAG0NM/Matlab-DSH) — Run MATLAB / GNU Octave locally or control a signed-in MATLAB Online session from DeepSeek Harness.
- [astro-theme-interleaf](https://github.com/DRAG0NM/astro-theme-interleaf) — Multilingual Astro blog theme for quiet reading, refined typography, and restrained Japanese aesthetics.
- [heartwork](https://github.com/DRAG0NM/heartwork) — Local-first health canvas measured against your own baseline, with an evidence-gated AI coach.
- [SiteMind](https://github.com/DRAG0NM/SiteMind) — Facility-asset cognitive multi-agent turning manuals, SOPs, tariffs, and work orders into provenance-tracked decisions.
