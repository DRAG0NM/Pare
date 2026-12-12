<p align="center">
  <img src="docs/images/zh-TW/banner.svg" alt="Pare：Windows 上的 AI 磁碟調查員" width="100%">
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="README.zh-CN.md">简体中文</a> · <b>繁體中文</b> · <a href="README.ja.md">日本語</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a>
</p>

<p align="center">
  <img alt="平台" src="https://img.shields.io/badge/platform-Windows%2011-0c0c0c?style=flat-square&labelColor=1b1b1b">
  <img alt="版本" src="https://img.shields.io/badge/version-0.4.1--preview-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="授權" src="https://img.shields.io/badge/license-MIT-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="Go" src="https://img.shields.io/badge/Go-core-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=go&logoColor=white">
  <img alt="Svelte" src="https://img.shields.io/badge/Svelte-UI-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=svelte&logoColor=white">
</p>

<p align="center">
  <a href="https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip"><img alt="下載 Windows 版" src="https://img.shields.io/badge/%E4%B8%8B%E8%BC%89%20Windows%20%E7%89%88-v0.4.1%20%E9%A0%90%E8%A6%BD%E7%89%88-d71920?style=for-the-badge&labelColor=0c0c0c&logo=windows&logoColor=white"></a>
</p>
<p align="center"><sub>可攜式壓縮檔 · 9.5 MB · 免安裝 · <a href="https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1">版本說明與檢查碼</a></sub></p>

# Pare

一般的清理軟體清的是每台電腦都有的快取，真正讓硬碟空間越來越少的，往往是只屬於這台電腦的問題：更新程式一遍又一遍重複下載同一個 300 MB 的安裝檔、WSL 虛擬磁碟只增不減、設定寫到錯誤的區段而被默默忽略，還有這台電腦永遠不會執行的平台所附帶的原生二進位檔。Pare 是 Windows 的 AI 磁碟調查員，它讀取掃描索引並交叉比對已安裝的程式與系統狀態，在把任何項目移入可還原的隔離區之前，先讓你確認每一項發現或指令。

<p align="center">
  <img src="docs/images/zh-TW/demo.gif" alt="掃描、AI 深入調查、確認與清理摘要" width="100%">
</p>
<p align="center"><sub>畫面錄自內建的示範模式，資料僅供示意。</sub></p>

## 主要特色

- **以調查取代規則比對。** 模型使用的工具都是唯讀的：查詢掃描索引、檢視檔案標頭與文字內容、列出已安裝的程式與執行中的處理程序，以及一組固定的診斷項目（WSL、驅動程式存放區、元件存放區、磁碟區陰影複製、Docker、休眠）。每項發現都附有佐證。
- **服務供應商任你選，也能用本機模型。** 支援三種介面協定——OpenAI Responses、Chat Completions 和 Anthropic Messages；預設 DeepSeek、Qwen、Kimi、Zhipu、OpenAI，也可以連接本機或區域網路裡的 Ollama、LM Studio、vLLM、llama.cpp，本機服務不需要填 API Key。
- **找出根本原因，也預防再次發生。** 每項發現都會說明這些浪費會不會再長回來。如果會，Pare 會提供預防步驟，例如替 WSL 內的 journald 設定大小上限，清理完成後只要按一下即可執行。
- **預設可還原。** 檔案與資料夾會移到同一個磁碟區的隔離區，可以依批次還原。永久刪除是獨立且需要你明確操作的步驟。
- **雙重檢查。** 受保護的位置、檔案識別資訊、掃描後的異動，以及已開啟的控制代碼，會在建立計畫時檢查一次，並在每次移動前再檢查一次。
- **數字是實測的。** 清理前後的可用空間是實際量測而來，不是估算；仍保留在隔離區的空間則另外列出。
- **掃描快速又完整。** 以平行方式列舉目錄；以系統管理員身分執行時會啟用備份權限，僅限系統存取的資料夾也會被計入，而不是被默默略過。

## 畫面一覽

<table>
  <tr>
    <td width="50%"><img src="docs/images/zh-TW/overview.png" alt="與樹狀圖連動的目錄樹"><br><sub><b>掃描</b>：目錄樹與樹狀圖連動，無法讀取的位置會另外列出，而不是算成零。</sub></td>
    <td width="50%"><img src="docs/images/zh-TW/investigate.png" alt="包含原因、佐證與處理選項的 AI 發現"><br><sub><b>AI 深入調查</b>：每項發現的原因、佐證、是否會再次增長，以及處理選項。</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/images/zh-TW/confirm.png" alt="列出確切指令與項目的確認對話方塊"><br><sub><b>確認</b>：確切的項目與指令、警告，以及是否需要系統管理員權限。</sub></td>
    <td width="50%"><img src="docs/images/zh-TW/summary.png" alt="包含實測可用空間與預防步驟的清理摘要"><br><sub><b>摘要</b>：實測的可用空間、仍留在隔離區的容量，以及一鍵預防。</sub></td>
  </tr>
</table>

## 快速安裝與使用

1. 下載 [Pare-0.4.1-win-x64.zip](https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip)（單獨的 `pare-desktop.exe` 與 SHA-256 檢查碼見[發行頁面](https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1)），解壓縮到任意目錄即可使用，無需安裝：

```powershell
Expand-Archive .\Pare-0.4.1-win-x64.zip -DestinationPath .\Pare
# 對照發行頁面的檢查碼驗證 SHA-256 後，以系統管理員身分執行 pare-desktop.exe
Get-FileHash .\Pare-0.4.1-win-x64.zip -Algorithm SHA256
```

2. 按右鍵選擇**以系統管理員身分執行**，才能看到完整掃描結果；非系統管理員模式下，只有 SYSTEM 能讀取的資料夾會單獨列為無法讀取。
3. 在 **Windows 11 x64** 上選擇目標磁碟，首次進入「清理」時設定 AI 服務供應商，開始深入調查並逐項確認。

命令列核心（`pare.exe`）也可直接用於指令碼或終端機排查：

```powershell
.\pare.exe scan --root 'D:\Workspace' --json '.\scan.json'
.\pare.exe plan --scan '.\scan.json' --json '.\plan.json'
```

## 設定說明

- **AI 服務供應商與介面協定。** 支援三種介面協定——**OpenAI Responses**（`openai-responses`）、**Chat Completions** 和 **Anthropic Messages**；預設 DeepSeek（預設走 Responses 協定的 `deepseek-flash`）、Qwen、Kimi、Zhipu 與 OpenAI。連接本機或區域網路內的 **Ollama**、**LM Studio**、**vLLM**、**llama.cpp** 時不需要填 API Key。
- **API Key 儲存。** 金鑰以 Windows DPAPI 加密儲存在 `%APPDATA%\Pare\advisor.json`，只有你的 Windows 帳戶可以解密。
- **調查深度與重試。** 每次深入調查可選 60、100、150 步；「繼續深挖」會沿用先前的調查範圍並累計總量。連線中斷或 `429`/`5xx` 回應會自動退避重試。
- **介面與報告語言。** 可在**設定**中切換英文、簡體中文、繁體中文、日文、法文與德文；AI 會以所選語言撰寫調查發現。
- **CLI 選項。** `pare plan` 支援 `--ttl`（預設 `24h`），`pare apply` 支援 `--quarantine`，可覆寫目標磁碟區上的預設 `\.pare-quarantine` 目錄。

**實測參考。** 在開發機上，一次標準深度的執行約需兩分鐘，消耗 130 萬至 150 萬個 token。配合 DeepSeek 的提示快取，五次執行總共花費 ¥0.73（每次約 ¥0.15）。

## 運作方式

```text
 Scan ──► AI deep dive ──► Confirm ──► Execute ──► Summary ──► Quarantine
 read-only   read-only tools   exact steps   quarantine first   measured     restore or
 index       + your consent    you approve   then templates     free space   purge later
```

| 階段 | 執行內容 |
|---|---|
| **掃描** | 以平行方式列舉磁碟機或資料夾，並建立包含大小、檔案 ID 與時間戳記的索引。重新分析點只會列出，不會跟隨進入。 |
| **深入調查** | 模型從總覽與本機計算出的異常線索（超大檔案、虛擬磁碟、大小相同的檔案群集、並存的多個版本、多平台二進位檔）開始，再用工具逐步縮小範圍，一旦證據足夠就回報發現。提供三種深度（60/100/150 步）；「繼續深挖」會沿用上一輪已檢查過的位置，只尋找尚未回報的問題，步數、token 與耗時以累計顯示。 |
| **確認** | 針對每個選擇的選項，顯示將要移動的檔案或將要執行的指令、警告，以及是否需要系統管理員權限。不在支援範本內的指令，必須勾選已讀過才能執行。 |
| **執行** | 先執行隔離。動作範本僅限白名單固定範本，所有使用者輸入參數均經正規表示式或白名單嚴格驗證（範本不接受自由輸入的 shell 指令）；多數直接呼叫目標程式，僅個別範本呼叫受控子命令（如透過 `sh -c` 寫入 journald 設定，或透過 `cmd.exe /d /c` 清理套件管理員快取）。 |
| **摘要** | 清理前後的可用空間、已隔離的位元組數（附清空按鈕）、各選項的結果，以及預防步驟。 |
| **隔離區** | 列出本機磁碟機上的每個批次，還原時不會覆蓋之後佔用原路徑的任何內容。底部是過往清理的簡單歷史記錄。 |

**支援的動作範本：** 將 WSL 發行版移到其他磁碟機、將其磁碟設為稀疏、壓縮或限制 journald 並清理 WSL 內的 apt、清理 npm 與 pip 快取、`docker system prune`、DISM 元件清理、刪除單一驅動程式套件、關閉休眠。

## 隱私與安全

- **哪些資料會離開你的電腦。** 目錄結構、檔案名稱，以及模型選擇讀取的檔案內容，會傳送給你設定的服務供應商。讀取類似憑證的檔案（SSH 金鑰、`.env`、瀏覽器登入資料、憑證、認證存放區）每次都需要你的同意。
- **模型能做什麼。** 它的工具都是唯讀的。它負責提出建議，Pare 負責驗證，由你決定。被掃描檔案中的文字一律視為資料，絕不當作指令。
- **金鑰存放在哪裡。** API 金鑰以 Windows DPAPI 加密，存放於 `%APPDATA%\Pare\advisor.json`，只有你的 Windows 帳戶能解密。
- **哪些位置絕不會動。** 磁碟區根目錄、`Windows`（其暫存、更新下載與傾印資料夾除外）、`System Volume Information`、資源回收筒、`Recovery`、使用者設定檔與 `AppData` 的根目錄、分頁檔與休眠檔、`ProgramData\Microsoft` 以及 `Program Files\WindowsApps`，無論模型提出什麼建議，執行器本身都會拒絕處理。

更多掃描邊界、模型上下文限制與平台相容細節見 [docs/known-limitations.md](docs/known-limitations.md)，漏洞回報與安全保證見 [SECURITY.md](SECURITY.md)。

## 從原始碼建置

```powershell
pnpm --dir desktop/frontend install
pnpm --dir desktop/frontend build
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pare-desktop.exe ./desktop
```

不需要 Wails CLI；Wails v2 僅作為 Go 程式庫使用。`pnpm --dir desktop/frontend dev` 會在瀏覽器中以內建的示範資料提供介面，方便調整版面。執行檔的圖示與版本資源由 [go-winres](https://github.com/tc-hib/go-winres) 依據 `desktop/winres` 產生。

命令列核心（`pare scan`、`plan`、`apply`、`undo`、`serve`）的說明請見 [docs/cli.zh-CN.md](docs/cli.zh-CN.md)（簡體中文）。設計說明與分階段路線圖位於 [docs/design.md](docs/design.md) 與 [docs/development-plan.md](docs/development-plan.md)（皆以中文撰寫）。

## 授權

Pare 以 [MIT 授權](LICENSE)發布。編譯進執行檔的所有元件的授權，彙整於 [desktop/THIRD_PARTY_LICENSES.txt](desktop/THIRD_PARTY_LICENSES.txt)；核心的相依套件聲明位於 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

## DRAG0NM 的更多專案

- [Pare-DSH](https://github.com/DRAG0NM/Pare-DSH) —— DeepSeek Harness 外掛，將 Pare 的唯讀 AI 磁碟調查與需逐次核准的可撤回隔離清理接入 DSH。
- [Bridge-DSH](https://github.com/DRAG0NM/Bridge-DSH) —— 面向 DeepSeek Harness（Web 與桌面端）的可視化委派控制面板與 TLS 憑證固定的 MCP 橋接工具。
- [Protean-DSH](https://github.com/DRAG0NM/Protean-DSH) —— 以資料定義電路設計：整合原理圖、網表與 ERC 檢查引擎，為 DeepSeek Harness 代理提供原生 EDA 工作流程。
- [Matlab-DSH](https://github.com/DRAG0NM/Matlab-DSH) —— 在 DeepSeek Harness 中於本機執行 MATLAB / GNU Octave，或控制已登入的 MATLAB Online 工作階段。
- [astro-theme-interleaf](https://github.com/DRAG0NM/astro-theme-interleaf) —— 著重安靜閱讀體驗、精緻排版與克制日式美學的 Astro 多語言部落格主題。
- [heartwork](https://github.com/DRAG0NM/heartwork) —— 以個人基線對照的本地優先健康畫布，內建經證據門控的 AI 教練。
- [SiteMind](https://github.com/DRAG0NM/SiteMind) —— 面向設施資產的認知型多代理，將手冊、SOP、費率表與工單轉化為可溯源的決策。
