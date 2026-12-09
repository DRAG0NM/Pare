# Known Limitations & Platform Notes

[简体中文](#已知限制与平台说明)

## Scan & Investigation Boundaries

- **Run-to-run variation.** Findings vary between runs. Large system items such as the WinSxS component store or duplicate driver packages are not reported every time; running a follow-up deep dive usually covers additional items.
- **Local model context windows.** Local models only see the context window they were started with. Pare shortens tool output and compacts earlier for local/LAN servers, which typically yields fewer findings than cloud models.
- **Application dependency judgement.** A model's judgement of whether an application still needs a file is not always consistent. Review items marked as needing caution carefully; quarantined files remain restorable.
- **Irreversible action templates and commands.** Action templates and user-confirmed commands (such as DISM cleanup, `docker system prune`, or WSL operations) cannot be undone via Pare's quarantine. Read the confirmation dialog carefully before proceeding.
- **NTFS metadata and reserved storage.** Directory enumeration cannot see NTFS metadata (`$MFT` and related system files) or Windows reserved storage, so a whole-volume scan lists less than total used space. Tools that read the MFT directly, such as WizTree, can inspect those entries.

## Platform & Binary Distribution Notes

- **Windows 10 compatibility.** Pare is tested on Windows 11 x64. Windows 10 x64 with the [WebView2 runtime](https://developer.microsoft.com/microsoft-edge/webview2/) installed should work, though it has not been verified in regular test runs.
- **Unsigned preview binaries.** Preview executables are not code-signed yet, so Windows SmartScreen may ask you to confirm on first launch. Always verify the SHA-256 checksum listed on the [GitHub Releases](https://github.com/DRAG0NM/Pare/releases) page before running.

---

# 已知限制与平台说明

## 扫描与调查边界

- **跨轮结果差异。** 每次深挖的结果不完全一致。WinSxS 组件存储、重复驱动包这类大项并非每轮都会报告；执行「继续深挖」通常能补全更多线索。
- **本地模型上下文限制。** 本地模型受限于启动时配置的上下文窗口。Pare 会针对本机/局域网模型缩短工具输出并提前压缩上下文，因此发现的问题数量通常会少于云端模型。
- **程序依赖判断需核对。** 模型判断“某个文件是否仍被程序占用或需要”时并非百分百稳定。标记为「需谨慎」的项目建议人工复核；文件类清理移入隔离区后仍可按批恢复。
- **模板与命令不可撤回。** 动作模板与确认执行的系统命令（如 DISM 清理、`docker system prune` 或 WSL 操作）执行后 Pare 无法通过隔离区撤回，请在确认弹窗中仔细核对。
- **NTFS 元数据与系统保留空间。** 目录枚举无法读取 NTFS 元数据（`$MFT` 等）及系统保留存储，因此整盘扫描统计的总量会低于系统显示的已用空间。如需排查这部分空间，可配合 WizTree 等直接读取 MFT 的工具查看。

## 平台兼容与分发说明

- **Windows 10 兼容性。** 当前在 Windows 11 x64 上完成测试。装有 [WebView2 运行时](https://developer.microsoft.com/microsoft-edge/webview2/) 的 Windows 10 理论上可运行，但尚未纳入日常实测。
- **未代码签名的预览构建。** 预览版可执行文件暂未做代码签名，首次打开时 Windows SmartScreen 可能会弹出提示。运行前请对照 [GitHub Releases](https://github.com/DRAG0NM/Pare/releases) 页面核对 SHA-256 校验值。
