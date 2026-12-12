<p align="center">
  <img src="docs/images/zh-CN/banner.svg" alt="Pare：Windows 上的 AI 磁盘调查员" width="100%">
</p>

<p align="center">
  <a href="README.md">English</a> · <b>简体中文</b> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a>
</p>

<p align="center">
  <img alt="平台" src="https://img.shields.io/badge/platform-Windows%2011-0c0c0c?style=flat-square&labelColor=1b1b1b">
  <img alt="版本" src="https://img.shields.io/badge/version-0.4.1--preview-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="许可证" src="https://img.shields.io/badge/license-MIT-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="Go" src="https://img.shields.io/badge/Go-core-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=go&logoColor=white">
  <img alt="Svelte" src="https://img.shields.io/badge/Svelte-UI-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=svelte&logoColor=white">
</p>

<p align="center">
  <a href="https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip"><img alt="下载 Windows 版" src="https://img.shields.io/badge/%E4%B8%8B%E8%BD%BD%20Windows%20%E7%89%88-v0.4.1%20%E9%A2%84%E8%A7%88%E7%89%88-d71920?style=for-the-badge&labelColor=0c0c0c&logo=windows&logoColor=white"></a>
</p>
<p align="center"><sub>便携压缩包 · 9.5 MB · 免安装 · <a href="https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1">发布说明与校验值</a></sub></p>

# Pare

常见清理软件只扫每台电脑都有的通用缓存，真正把磁盘撑满的，往往是只属于这台机器的问题：更新器反复重下同一个几百 MB 安装包、只增不减的 WSL 虚拟磁盘、写错位置失效的配置，或者永远用不上的跨平台原生二进制。Pare 是面向 Windows 的 AI 磁盘调查员，它读取扫描索引并核对已装软件与系统状态，在把文件移入可撤回隔离区之前，先把每项发现的来龙去脉与处理选项交给你确认。

<p align="center">
  <img src="docs/images/zh-CN/demo.gif" alt="扫描、AI 深挖、确认执行和清理统计" width="100%">
</p>
<p align="center"><sub>画面来自内置的演示模式，数据仅作示意。</sub></p>

## 功能亮点

- **调查，而不是套规则。** 模型只拿到只读工具：查询扫描索引、看文件头和文本内容、列出已安装软件和正在运行的进程，以及一组固定的诊断命令（WSL、驱动库、组件存储、卷影副本、Docker、休眠）。每条发现都附带证据。
- **服务商随你选，也能用本机模型。** 支持三种接口协议——OpenAI Responses、Chat Completions 和 Anthropic Messages；预置 DeepSeek、通义千问、Kimi、智谱、OpenAI，也可以接本机或局域网里的 Ollama、LM Studio、vLLM、llama.cpp，本地服务不用填 API Key。
- **找根因，也防复发。** 每条发现都会说明会不会再长出来。会的话，Pare 给出防止复发的动作，比如给 WSL 里的 journald 日志设上限，清理完可以一键执行。
- **默认可撤回。** 文件和文件夹移入同一块盘上的隔离区，可以按批次恢复。永久删除是单独的一步，需要你明确操作。
- **执行前再核对一次。** 受保护的位置、文件身份、扫描后有没有变化、有没有程序占用，生成方案时检查一遍，真正移动前再检查一遍。
- **数字是实测的。** 清理前后的可用空间来自实际读数，不是估算；还留在隔离区里的空间单独列出。
- **扫得快，也扫得全。** 目录并行读取；以管理员身份运行时启用备份权限，只对系统开放的文件夹也会被统计，不会悄悄漏掉。

## 界面一览

<table>
  <tr>
    <td width="50%"><img src="docs/images/zh-CN/overview.png" alt="目录树与 treemap 联动"><br><sub><b>扫描</b>：目录树和 treemap 联动，读不到的位置单独列出，不会算成 0。</sub></td>
    <td width="50%"><img src="docs/images/zh-CN/investigate.png" alt="AI 发现：原因、证据和处理方案"><br><sub><b>AI 深挖</b>：每条发现的原因、证据、会不会复发和可选方案。</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/images/zh-CN/confirm.png" alt="确认执行：列出具体文件和命令"><br><sub><b>确认执行</b>：具体的文件和命令、风险提示，以及是否需要管理员权限。</sub></td>
    <td width="50%"><img src="docs/images/zh-CN/summary.png" alt="清理统计：实测可用空间和防止复发"><br><sub><b>清理统计</b>：实测的可用空间、隔离区里还剩多少，以及一键防止复发。</sub></td>
  </tr>
</table>

## 快速安装与使用

1. 下载 [Pare-0.4.1-win-x64.zip](https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip)（单独的 `pare-desktop.exe` 与 SHA-256 校验值见[发布页](https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1)），解压到任意目录即可使用，无需安装：

```powershell
Expand-Archive .\Pare-0.4.1-win-x64.zip -DestinationPath .\Pare
# 对照发布页校验 SHA-256 后，以管理员身份运行 pare-desktop.exe
Get-FileHash .\Pare-0.4.1-win-x64.zip -Algorithm SHA256
```

2. 右键选择 **以管理员身份运行**，才能看到完整扫描结果；非管理员模式下，只对系统开放的文件夹会单独列为读不到。
3. 在 **Windows 11 x64** 上选择目标磁盘，首次进入「清理」时配好 AI 服务商，开始深挖并逐项确认。

命令行核心（`pare.exe`）也可直接用于脚本或终端排查：

```powershell
.\pare.exe scan --root 'D:\Workspace' --json '.\scan.json'
.\pare.exe plan --scan '.\scan.json' --json '.\plan.json'
```

## 配置说明

- **AI 服务商与接口协议。** 支持三种接口协议——**OpenAI Responses**（`openai-responses`）、**Chat Completions** 和 **Anthropic Messages**；预置 DeepSeek（默认走 Responses 协议的 `deepseek-flash`）、通义千问、Kimi、智谱与 OpenAI。接入本机或局域网内的 **Ollama**、**LM Studio**、**vLLM**、**llama.cpp** 时无需填写 API Key。
- **API Key 存储。** 密钥通过 Windows DPAPI 加密保存在 `%APPDATA%\Pare\advisor.json`，只有当前 Windows 账户可以解密。
- **深挖档位与重试。** 提供 60 / 100 / 150 步三档深度；「继续深挖」会沿用上一轮排查记录并累计步数、tokens 与用时。遇到网络瞬断或 `429`/`5xx` 响应会自动退避重试。
- **界面与报告语言。** 可在「设置」中切换简体中文、繁体中文、英文、日文、法文和德文，AI 输出也会同步切换为所选语言。
- **CLI 参数。** `pare plan` 支持 `--ttl`（默认 `24h`）；`pare apply` 支持 `--quarantine` 自定义同盘隔离目录（默认 `\.pare-quarantine`）。

**实测参考。** 开发机上一次标准档深挖约两分钟、消耗 130 万到 150 万 tokens；配合 DeepSeek 缓存命中折扣，五次运行共花费 ¥0.73（单次约 ¥0.15）。

## 工作流程

```text
 扫描 ──► AI 深挖 ──► 确认执行 ──► 执行 ──► 清理统计 ──► 隔离区
 只读索引   只读工具        你逐项确认    先隔离       实测空间      恢复或
            敏感文件需同意                再跑模板                   永久清空
```

| 阶段 | 做什么 |
|---|---|
| **扫描** | 并行读取磁盘或文件夹，建立大小、文件 ID 和修改时间的索引。重解析点只列出，不跟进。 |
| **AI 深挖** | 模型先看总览和本地算出的异常线索（超大文件、虚拟磁盘、同尺寸文件扎堆、多版本并存、多平台二进制），再用工具逐步缩小范围，证据够了就报告。有三个深度可选（60/100/150 步）；「继续深挖」会沿用上一轮已经查过的位置，只去找还没报告过的问题，步数、tokens 和用时按累计显示。 |
| **确认执行** | 对每个选中的方案，列出要移动的文件或要运行的命令、风险提示和是否需要管理员权限。模板以外的命令必须勾选“已读懂”才能执行。 |
| **执行** | 先执行隔离。动作模板仅限白名单固定模板，所有用户输入参数均经正则或白名单严格校验（模板不接受自由输入的 shell 命令）；多数直接调用目标程序，仅个别模板调用受控子命令（如通过 `sh -c` 写入 journald 配置，或通过 `cmd.exe /d /c` 清理包管理缓存）。 |
| **清理统计** | 清理前后的可用空间、隔离中的大小和清空按钮、每个方案的结果，以及防止复发的动作。 |
| **隔离区** | 列出本地各盘的隔离批次；恢复时不会覆盖原位置上已经出现的新文件。页面底部是一份简单的清理记录。 |

**受支持的动作模板：** 把 WSL 发行版迁到其他盘、把它的虚拟磁盘设为稀疏、压缩或限制 WSL 内的 journald 日志、清理 WSL 内的 apt 缓存、清理 npm 和 pip 缓存、`docker system prune`、DISM 组件清理、删除一个驱动包、关闭休眠。

## 隐私与安全

- **哪些内容会发出去。** 目录结构、文件名，以及模型选择读取的文件内容，会发送给你配置的服务商。读取密钥类文件（SSH 密钥、`.env`、浏览器登录数据、证书、凭据库）的内容，每次都要你同意。
- **模型能做什么。** 它的工具都是只读的。它负责提建议，Pare 负责校验，最后由你决定。被扫描文件里的文字只当作数据，不会被当成指令。
- **API Key 存在哪里。** 用 Windows DPAPI 加密保存在 `%APPDATA%\Pare\advisor.json`，只有你的 Windows 账户能解密。
- **哪些位置不会动。** 卷根目录、`Windows`（其中的临时、更新下载和转储文件夹除外）、`System Volume Information`、回收站、`Recovery`、用户目录和 `AppData` 的根、页面文件和休眠文件、`ProgramData\Microsoft`、`Program Files\WindowsApps`。无论模型怎么建议，执行器都会拒绝处理这些位置。

更多扫描边界、模型上下文限制与平台兼容细节见 [docs/known-limitations.md](docs/known-limitations.md)，漏洞报告与安全边界见 [SECURITY.md](SECURITY.md)。

## 从源码构建

```powershell
pnpm --dir desktop/frontend install
pnpm --dir desktop/frontend build
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pare-desktop.exe ./desktop
```

不需要 Wails CLI，Wails v2 只作为 Go 库使用。`pnpm --dir desktop/frontend dev` 会在浏览器里用内置演示数据打开界面，方便调整布局。程序图标和版本信息由 [go-winres](https://github.com/tc-hib/go-winres) 根据 `desktop/winres` 生成。

命令行核心（`pare scan`、`plan`、`apply`、`undo`、`serve`）的说明见 [docs/cli.zh-CN.md](docs/cli.zh-CN.md)。设计说明和分阶段计划见 [docs/design.md](docs/design.md) 和 [docs/development-plan.md](docs/development-plan.md)。

## 许可证

Pare 以 [MIT 许可证](LICENSE) 发布。编译进程序的所有依赖的许可证汇总在 [desktop/THIRD_PARTY_LICENSES.txt](desktop/THIRD_PARTY_LICENSES.txt)；核心依赖的说明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

## DRAG0NM 的更多项目

- [Pare-DSH](https://github.com/DRAG0NM/Pare-DSH) —— DeepSeek Harness 插件，将 Pare 的只读 AI 磁盘调查与需审批的可撤回隔离清理接入 DSH。
- [Bridge-DSH](https://github.com/DRAG0NM/Bridge-DSH) —— 面向 DeepSeek Harness（Web 与桌面端）的可视化委派控制面板与 TLS 证书固定 MCP 桥接工具。
- [Protean-DSH](https://github.com/DRAG0NM/Protean-DSH) —— 以数据定义电路设计：集原理图、网表与 ERC 检查引擎于一体，为 DeepSeek Harness 智能体提供原生 EDA 工作流。
- [Matlab-DSH](https://github.com/DRAG0NM/Matlab-DSH) —— 在 DeepSeek Harness 中本地运行 MATLAB / GNU Octave，或控制已登录的 MATLAB Online 会话。
- [astro-theme-interleaf](https://github.com/DRAG0NM/astro-theme-interleaf) —— 注重安静阅读体验、精致排版与克制日式美学的 Astro 多语言博客主题。
- [heartwork](https://github.com/DRAG0NM/heartwork) —— 基于个人基线对比的本地优先健康画布，内置经证据门控的 AI 教练。
- [SiteMind](https://github.com/DRAG0NM/SiteMind) —— 面向设施资产的认知型多智能体，将手册、SOP、费率表与工单转化为可溯源的决策。
