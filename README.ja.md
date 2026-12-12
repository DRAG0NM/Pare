<p align="center">
  <img src="docs/images/ja/banner.svg" alt="Pare — Windows 向け AI ディスク調査員" width="100%">
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <b>日本語</b> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a>
</p>

<p align="center">
  <img alt="プラットフォーム" src="https://img.shields.io/badge/platform-Windows%2011-0c0c0c?style=flat-square&labelColor=1b1b1b">
  <img alt="バージョン" src="https://img.shields.io/badge/version-0.4.1--preview-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="ライセンス" src="https://img.shields.io/badge/license-MIT-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="Go" src="https://img.shields.io/badge/Go-core-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=go&logoColor=white">
  <img alt="Svelte" src="https://img.shields.io/badge/Svelte-UI-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=svelte&logoColor=white">
</p>

<p align="center">
  <a href="https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip"><img alt="Windows 版をダウンロード" src="https://img.shields.io/badge/Windows%20%E7%89%88%E3%82%92%E3%83%80%E3%82%A6%E3%83%B3%E3%83%AD%E3%83%BC%E3%83%89-v0.4.1%20%E3%83%97%E3%83%AC%E3%83%93%E3%83%A5%E3%83%BC-d71920?style=for-the-badge&labelColor=0c0c0c&logo=windows&logoColor=white"></a>
</p>
<p align="center"><sub>ポータブル zip · 9.5 MB · インストーラー不要 · <a href="https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1">リリースノートとチェックサム</a></sub></p>

# Pare

市販のクリーナーが消すのは、どの PC にもあるキャッシュです。実際に消えていく容量は、たいてい 1 台の PC に固有のものです。同じ 300 MB のインストーラーを何度もダウンロードし続けるアップデーター、増える一方で縮まない WSL のディスク、誤ったセクションに書かれて黙って無視されている設定、この PC では決して動かないプラットフォーム向けのネイティブバイナリなどです。Pare は Windows 向けの AI ディスク調査員で、スキャン結果を読み、インストール済みのプログラムやシステムの状態と照合し、ファイルを元に戻せる隔離領域へ移す前に、すべての項目やコマンドをあなたに確認させます。

<p align="center">
  <img src="docs/images/ja/demo.gif" alt="スキャン、AI による調査、確認、クリーンアップの概要" width="100%">
</p>
<p align="center"><sub>画面は内蔵のデモモードで録画したものです。データは説明用です。</sub></p>

## 特長

- **ルール照合ではなく、調査します。** モデルが使うのは読み取り専用のツールです。スキャンインデックス、ファイルヘッダーとテキスト、インストール済みプログラム、実行中のプロセス、そして固定の診断項目（WSL、ドライバーストア、コンポーネントストア、シャドウコピー、Docker、休止状態）を参照できます。すべての発見には根拠が付きます。
- **プロバイダーは自由、ローカルモデルも使えます。** OpenAI Responses、Chat Completions、Anthropic Messages の 3 つのプロトコルに対応し、DeepSeek、Qwen、Kimi、Zhipu、OpenAI をプリセット。同じマシンや LAN 上の Ollama、LM Studio、vLLM、llama.cpp なら API キーは不要です。
- **根本原因と再発防止。** それぞれの発見について、その無駄が再び増えるかどうかを示します。増える場合、Pare は再発防止の手順を提案します。たとえば WSL 内の journald に上限を設ける手順で、クリーンアップの後にワンクリックで実行できます。
- **既定で元に戻せます。** ファイルとフォルダーは同じボリューム内の隔離フォルダーへ移動され、バッチ単位で復元できます。完全削除は、明示的に行う別のステップです。
- **二重のチェック。** 保護された場所、ファイルの同一性、スキャン以降の変更、開いているハンドルは、プランの作成時と、各項目を移動する直前の 2 回確認されます。
- **数字は実測です。** クリーンアップ前後の空き容量は推定ではなく実測値で、隔離フォルダーにまだ残っている容量は別に報告されます。
- **高速で漏れのないスキャン。** ディレクトリを並列に列挙します。管理者権限で実行した場合はバックアップ権限を使うため、システム専用のフォルダーも読み飛ばされず、集計に含まれます。

## 画面で見る

<table>
  <tr>
    <td width="50%"><img src="docs/images/ja/overview.png" alt="ツリーマップと連動するディレクトリツリー"><br><sub><b>スキャン</b> — ディレクトリツリーとツリーマップ。読み取れない場所は 0 として数えず、一覧に表示します。</sub></td>
    <td width="50%"><img src="docs/images/ja/investigate.png" alt="原因、根拠、選択肢を示す AI の発見"><br><sub><b>AI による詳細調査</b> — 各発見の原因、根拠、再増加の有無、選択肢。</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/images/ja/confirm.png" alt="実行するコマンドと項目を正確に示す確認ダイアログ"><br><sub><b>確認</b> — 正確な項目とコマンド、警告、管理者権限が必要かどうか。</sub></td>
    <td width="50%"><img src="docs/images/ja/summary.png" alt="実測の空き容量と再発防止の手順を示すクリーンアップの概要"><br><sub><b>概要</b> — 実測の空き容量、隔離フォルダーに残っている容量、ワンクリックの再発防止。</sub></td>
  </tr>
</table>

## はじめに

1. [Pare-0.4.1-win-x64.zip](https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip) をダウンロードし（単体の `pare-desktop.exe` と SHA-256 チェックサムは[リリースページ](https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1)にあります）、好きな場所に展開します。インストールは不要です：

```powershell
Expand-Archive .\Pare-0.4.1-win-x64.zip -DestinationPath .\Pare
# リリースページのチェックサムで SHA-256 を確認してから、pare-desktop.exe を管理者として実行します
Get-FileHash .\Pare-0.4.1-win-x64.zip -Algorithm SHA256
```

2. 完全なスキャンを行うには、右クリックして**管理者として実行**を選びます。昇格しない場合、SYSTEM だけが読み取れるフォルダーは読み取り不可として別に表示されます。
3. **Windows 11 x64** でドライブを選び、クリーンアップの段階に初めて入るときに AI プロバイダーを設定し、詳細調査を開始して、各発見を確認します。

スクリプトやヘッドレスでの作業には、コマンドラインコア（`pare.exe`）をターミナルから直接実行できます：

```powershell
.\pare.exe scan --root 'D:\Workspace' --json '.\scan.json'
.\pare.exe plan --scan '.\scan.json' --json '.\plan.json'
```

## 設定

- **AI プロバイダーとプロトコル。** 3 つのプロトコル——**OpenAI Responses**（`openai-responses`）、**Chat Completions**、**Anthropic Messages**——に対応し、DeepSeek（既定では Responses 経由の `deepseek-flash`）、Qwen、Kimi、Zhipu、OpenAI をプリセットしています。**Ollama**、**LM Studio**、**vLLM**、**llama.cpp** をローカルまたは LAN で動かす場合、API キーは不要です。
- **API キーの保存。** キーは Windows DPAPI で暗号化して `%APPDATA%\Pare\advisor.json` に保存され、あなたの Windows アカウントだけが復号できます。
- **調査の深さと再試行。** 詳細調査は 1 回あたり 60、100、150 ステップから選べます。「続けて深掘り」は前回までの調査範囲を引き継ぎ、合計を累計します。ストリームの切断や `429`/`5xx` 応答は自動でバックオフして再試行します。
- **インターフェースとレポートの言語。** **設定**で英語、簡体字中国語、繁体字中国語、日本語、フランス語、ドイツ語を切り替えられます。AI も選択した言語で発見を書きます。
- **CLI オプション。** `pare plan` は `--ttl`（既定 `24h`）を受け付け、`pare apply` は `--quarantine` で対象ボリュームの既定 `\.pare-quarantine` ディレクトリを上書きできます。

**ベンチマーク。** 開発機では、標準の深さの実行に約 2 分、130 万〜150 万トークンを要しました。DeepSeek のプロンプトキャッシュにより、5 回の実行で合計 ¥0.73（1 回あたり約 ¥0.15）でした。

## 仕組み

```text
 Scan ──► AI deep dive ──► Confirm ──► Execute ──► Summary ──► Quarantine
 read-only   read-only tools   exact steps   quarantine first   measured     restore or
 index       + your consent    you approve   then templates     free space   purge later
```

| 段階 | 内容 |
|---|---|
| **スキャン** | ドライブまたはフォルダーを並列に列挙し、サイズ、ファイル ID、タイムスタンプのインデックスを作成します。リパースポイントは一覧に載せるだけで、たどりません。 |
| **詳細調査** | モデルは、概要とローカルで算出した異常のヒント（巨大なファイル、仮想ディスク、同じサイズのファイル群、並存する複数バージョン、マルチプラットフォームのバイナリ）から始め、ツールで絞り込み、証拠がそろった時点で発見を報告します。深さは 3 段階（60/100/150 ステップ）。「続けて深掘り」は前回すでに確認した場所を引き継ぎ、まだ報告していない問題だけを探し、ステップ・トークン・時間は累計で表示します。 |
| **確認** | 選んだ各選択肢について、移動されるファイルや実行されるコマンド、警告、管理者権限が必要かどうかを表示します。サポート対象のテンプレート以外のコマンドは、内容を読んだことにチェックを入れる必要があります。 |
| **実行** | 隔離が先に実行されます。アクションテンプレートは固定テンプレートの許可リストに限られ、すべてのユーザー入力パラメータは正規表現または許可リストで厳密に検証されます（テンプレートは自由入力のシェルコマンドを受け付けません）。大半は対象のバイナリを直接呼び出し、一部のテンプレートだけが制御されたサブコマンドを呼び出します（`sh -c` で journald 設定を書き込む、`cmd.exe /d /c` でパッケージマネージャーのキャッシュを消去するなど）。 |
| **概要** | クリーンアップ前後の空き容量、隔離中のバイト数（完全削除ボタン付き）、選択肢ごとの結果、再発防止の手順。 |
| **隔離フォルダー** | ローカルドライブ上のすべてのバッチ。復元時は、その後に元のパスを使い始めたものを上書きしません。下部には、過去のクリーンアップのシンプルな履歴があります。 |

**サポート対象のアクションテンプレート：** WSL ディストリビューションを別のドライブへ移動、そのディスクをスパース化、WSL 内の journald の圧縮または上限設定と apt のクリーンアップ、npm と pip のキャッシュのクリーンアップ、`docker system prune`、DISM によるコンポーネントのクリーンアップ、ドライバーパッケージ 1 件の削除、休止状態の無効化。

## プライバシーと安全性

- **外部へ送信されるもの。** ディレクトリ構造、ファイル名、モデルが読むことを選んだファイルの内容は、設定したプロバイダーへ送信されます。資格情報に類するファイル（SSH キー、`.env`、ブラウザーのログインデータ、証明書、資格情報ストア）の読み取りには、そのたびにあなたの同意が必要です。
- **モデルにできること。** ツールはすべて読み取り専用です。モデルが提案し、Pare が検証し、あなたが決めます。スキャン対象のファイル内のテキストはデータとして扱い、指示としては扱いません。
- **キーの保管場所。** API キーは Windows DPAPI で暗号化して `%APPDATA%\Pare\advisor.json` に保存され、あなたの Windows アカウントだけが復号できます。
- **決して触れない場所。** ボリュームのルート、`Windows`（その一時フォルダー、更新ダウンロード、ダンプのフォルダーを除く）、`System Volume Information`、ごみ箱、`Recovery`、プロファイルと `AppData` のルート、ページファイルと休止状態ファイル、`ProgramData\Microsoft`、`Program Files\WindowsApps` は、モデルが何を提案しても、実行側が拒否します。

スキャンの対象範囲、モデルのコンテキストに関する注意、プラットフォーム互換性の詳細は [docs/known-limitations.md](docs/known-limitations.md)、脆弱性の報告とセキュリティ保証は [SECURITY.md](SECURITY.md) を参照してください。

## ソースからのビルド

```powershell
pnpm --dir desktop/frontend install
pnpm --dir desktop/frontend build
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pare-desktop.exe ./desktop
```

Wails CLI は不要です。Wails v2 は Go のライブラリとして使っています。`pnpm --dir desktop/frontend dev` を実行すると、レイアウト作業用に、内蔵のデモデータを使ったインターフェースをブラウザーで表示できます。実行ファイルのアイコンとバージョンリソースは、[go-winres](https://github.com/tc-hib/go-winres) で `desktop/winres` から生成されます。

コマンドラインのコア（`pare scan`、`plan`、`apply`、`undo`、`serve`）は [docs/cli.md](docs/cli.md) で説明しています。設計ノートと段階的なロードマップは [docs/design.md](docs/design.md) と [docs/development-plan.md](docs/development-plan.md) にあります（どちらも中国語で書かれています）。

## ライセンス

Pare は [MIT ライセンス](LICENSE)で公開されています。実行ファイルにコンパイルされているすべてのもののライセンスは [desktop/THIRD_PARTY_LICENSES.txt](desktop/THIRD_PARTY_LICENSES.txt) にまとめてあり、コアの依存関係に関する告知は [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) にあります。

## DRAG0NM の他のプロジェクト

- [Pare-DSH](https://github.com/DRAG0NM/Pare-DSH) —— Pare の読み取り専用 AI ディスク調査と、承認を挟む元に戻せる隔離クリーンアップを DSH に組み込む DeepSeek Harness プラグイン。
- [Bridge-DSH](https://github.com/DRAG0NM/Bridge-DSH) —— DeepSeek Harness（Web 版・デスクトップ版）向けの可視化された委譲コントロールパネルと、TLS 証明書ピン留めによる MCP ブリッジ。
- [Protean-DSH](https://github.com/DRAG0NM/Protean-DSH) —— 回路設計をデータとして扱う：回路図、ネットリスト、ERC エンジンを一体化し、DeepSeek Harness のエージェントにネイティブな EDA ワークフローを提供。
- [Matlab-DSH](https://github.com/DRAG0NM/Matlab-DSH) —— DeepSeek Harness から MATLAB / GNU Octave をローカルで実行するか、サインイン済みの MATLAB Online セッションを操作。
- [astro-theme-interleaf](https://github.com/DRAG0NM/astro-theme-interleaf) —— 静かな読書体験、洗練されたタイポグラフィ、控えめな和の美学を重視した Astro 製の多言語ブログテーマ。
- [heartwork](https://github.com/DRAG0NM/heartwork) —— 個人のベースラインと比較するローカルファーストの健康キャンバス。エビデンスに基づくゲート付き AI コーチを内蔵。
- [SiteMind](https://github.com/DRAG0NM/SiteMind) —— 施設・資産向けの認知型マルチエージェント。マニュアル、SOP、料金表、作業指示書を来歴付きの意思決定に変換。
