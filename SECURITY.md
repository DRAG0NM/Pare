# Security Policy

[简体中文](#安全策略)

## Supported Versions

Security fixes are provided for the latest `0.4.x` release line.

| Version | Supported |
|---|---|
| `0.4.x` | Yes |
| `< 0.4.0` | No |

## Reporting a Vulnerability

- **Sensitive security issues:** Please report vulnerabilities privately through [GitHub Security Advisories](https://github.com/DRAG0NM/Pare/security/advisories/new). Include reproduction steps, affected version, and impact, and wait for a fix before disclosing details.
- **Non-sensitive bugs or feature requests:** Open a regular issue on [GitHub Issues](https://github.com/DRAG0NM/Pare/issues). Do not post unredacted local paths, API keys, or exploit payloads in public issues.

## Security Boundaries

- **Read-only AI tooling & prompt-injection defense.** During deep dives, the model only receives read-only inspection tools. File contents returned from scanned directories are treated strictly as data, never as instructions.
- **Explicit consent for credential-like files.** Reading sensitive targets (SSH keys, `.env` files, browser login data, certificates, and credential stores) requires explicit per-call confirmation from the user.
- **Executor-enforced protected paths.** The executor rejects volume roots, `Windows` (outside temp, update-download, and dump folders), `System Volume Information`, the recycle bin, `Recovery`, user profile and `AppData` roots, page/hibernation files, `ProgramData\Microsoft`, and `Program Files\WindowsApps`, regardless of what a model proposes.
- **Two-stage validation & same-volume quarantine.** File identity, modification timestamps, reparse points, and open handles are checked when building a plan and re-checked under an exclusive handle right before moving into a same-volume quarantine (`\.pare-quarantine`). Supported action templates are restricted to an allowlist of fixed templates with all user parameters strictly validated by regex or allowlist (templates never take free-form shell input); most invoke binaries directly, while specific ones run controlled subcommands (such as `sh -c` to write journald config or `cmd.exe /d /c` to clear package manager caches).
- **Encrypted local key storage.** Configured AI provider keys are encrypted with Windows DPAPI under `%APPDATA%\Pare\advisor.json` and can only be decrypted by the current Windows user account.
- **Unsigned binary verification.** Preview releases are not currently Authenticode-signed and may trigger a Windows SmartScreen prompt; verify downloaded archives and `pare-desktop.exe` against the SHA-256 checksums published on the release page.

---

# 安全策略

## 支持的版本

当前仅对最新 `0.4.x` 系列提供安全修复。

| 版本 | 是否支持 |
|---|---|
| `0.4.x` | 支持 |
| `< 0.4.0` | 不再支持 |

## 漏洞报告方式

- **安全漏洞（需保密）：** 请通过 [GitHub Security Advisories](https://github.com/DRAG0NM/Pare/security/advisories/new) 私有通道提交，附上复现步骤、受影响版本与影响范围，并在修复发布前避免公开细节。
- **非敏感 Bug 或功能建议：** 可在 [GitHub Issues](https://github.com/DRAG0NM/Pare/issues) 提交公开 Issue；请勿在公开 Issue 中附带未脱敏的本机路径、API Key 或可利用的攻击载荷。

## 安全边界

- **只读 AI 工具与提示注入隔离：** 深挖阶段模型仅能调用只读排查工具；扫描文件返回的内容一律视为纯数据，不作为执行指令。
- **敏感文件逐次确认：** 读取密钥类目标（SSH 密钥、`.env`、浏览器登录数据、证书、凭据库）的内容每次都必须经用户明确同意。
- **执行器硬编码保护路径：** 无论模型给出什么建议，执行器自身都会拒绝处理卷根目录、`Windows`（临时/更新下载/转储目录除外）、`System Volume Information`、回收站、`Recovery`、用户目录与 `AppData` 根、页面文件与休眠文件、`ProgramData\Microsoft` 以及 `Program Files\WindowsApps`。
- **双重校验与同盘隔离：** 生成方案时检查一次，真正移动前再以独占句柄复核文件身份、变更状态、重解析点与占用情况，默认先移入同盘隔离区（`\.pare-quarantine`）；受支持的动作模板仅限白名单固定模板，所有用户输入参数均经正则或白名单严格校验（模板不接受自由输入的 shell 命令）；多数直接调用目标程序，仅个别模板调用受控子命令（如通过 `sh -c` 写入 journald 配置，或通过 `cmd.exe /d /c` 清理包管理缓存）。
- **本地凭据存储：** AI 服务商 API Key 通过 Windows DPAPI 加密保存在 `%APPDATA%\Pare\advisor.json`，仅当前 Windows 账户可解密。
- **未签名二进制提示：** 预览版二进制暂未做代码签名，首次打开可能触发 SmartScreen 提示；运行前请核对发布页提供的 SHA-256 校验值。
