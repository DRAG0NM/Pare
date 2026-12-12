<p align="center">
  <img src="docs/images/de/banner.svg" alt="Pare — Ein KI-Ermittler für Windows-Datenträger" width="100%">
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.fr.md">Français</a> · <b>Deutsch</b>
</p>

<p align="center">
  <img alt="Plattform" src="https://img.shields.io/badge/platform-Windows%2011-0c0c0c?style=flat-square&labelColor=1b1b1b">
  <img alt="Version" src="https://img.shields.io/badge/version-0.4.1--preview-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="Lizenz" src="https://img.shields.io/badge/license-MIT-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="Go" src="https://img.shields.io/badge/Go-core-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=go&logoColor=white">
  <img alt="Svelte" src="https://img.shields.io/badge/Svelte-UI-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=svelte&logoColor=white">
</p>

<p align="center">
  <a href="https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip"><img alt="Für Windows herunterladen" src="https://img.shields.io/badge/F%C3%BCr%20Windows%20herunterladen-v0.4.1%20Vorschau-d71920?style=for-the-badge&labelColor=0c0c0c&logo=windows&logoColor=white"></a>
</p>
<p align="center"><sub>Portable Zip-Datei · 9.5 MB · ohne Installer · <a href="https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1">Versionshinweise und Prüfsummen</a></sub></p>

# Pare

Handelsübliche Cleaner räumen die Caches auf, die jeder hat. Der Speicherplatz, der tatsächlich verschwindet, hängt meist an einem einzelnen Rechner: ein Updater, der immer wieder denselben 300-MB-Installer herunterlädt, eine WSL-Festplatte, die wächst, aber nie schrumpft, eine Einstellung, die in den falschen Abschnitt geschrieben und stillschweigend ignoriert wurde, native Binärdateien für Plattformen, die dieser PC nie ausführen wird. Pare ist ein KI-Ermittler für Windows-Datenträger: Er liest Ihren Scan, gleicht installierte Programme und den Systemzustand ab und lässt Sie jeden Eintrag oder Befehl bestätigen, bevor etwas in eine umkehrbare Quarantäne verschoben wird.

<p align="center">
  <img src="docs/images/de/demo.gif" alt="Scan, KI-Untersuchung, Bestätigung und Zusammenfassung der Bereinigung" width="100%">
</p>
<p align="center"><sub>Bildschirme aus dem integrierten Demomodus aufgenommen; die Daten dienen nur der Veranschaulichung.</sub></p>

## Highlights

- **Untersucht, statt Regeln abzugleichen.** Das Modell arbeitet mit schreibgeschützten Werkzeugen: dem Scan-Index, Dateiköpfen und Text, installierten Programmen, laufenden Prozessen und einem festen Satz von Diagnosen (WSL, Treiberspeicher, Komponentenspeicher, Schattenkopien, Docker, Ruhezustand). Jeder Befund wird mit Belegen geliefert.
- **Jeder Anbieter, auch Ihr eigenes Gerät.** Drei Protokolle — OpenAI Responses, Chat Completions und Anthropic Messages — mit Voreinstellungen für DeepSeek, Qwen, Kimi, Zhipu und OpenAI sowie Ollama, LM Studio, vLLM und llama.cpp lokal oder im LAN, ganz ohne API Key.
- **Ursachen und Vorbeugung.** Jeder Befund gibt an, ob die Verschwendung wieder anwachsen wird. Wenn ja, bietet Pare einen Vorbeugungsschritt an, etwa journald innerhalb von WSL zu begrenzen, den Sie nach der Bereinigung mit einem Klick ausführen können.
- **Standardmäßig umkehrbar.** Dateien und Ordner werden in eine Quarantäne auf demselben Volume verschoben und lassen sich Stapel für Stapel wiederherstellen. Das endgültige Löschen ist ein eigener, ausdrücklicher Schritt.
- **Doppelt geprüft.** Geschützte Speicherorte, Dateiidentität, Änderungen seit dem Scan und offene Handles werden beim Erstellen des Plans und noch einmal unmittelbar vor jedem Verschieben geprüft.
- **Ehrliche Zahlen.** Der freie Speicherplatz vor und nach einer Bereinigung wird gemessen, nicht geschätzt; Speicherplatz, der noch in der Quarantäne belegt ist, wird gesondert ausgewiesen.
- **Schnelle, vollständige Scans.** Parallele Verzeichnisaufzählung, mit Sicherungsberechtigung bei erhöhten Rechten, sodass Ordner, die nur das System lesen darf, mitgezählt statt stillschweigend übersprungen werden.

## Ein genauerer Blick

<table>
  <tr>
    <td width="50%"><img src="docs/images/de/overview.png" alt="Verzeichnisbaum, verknüpft mit einer Treemap"><br><sub><b>Scan</b> — Verzeichnisbaum und Treemap; nicht lesbare Orte werden aufgelistet, statt als null gezählt zu werden.</sub></td>
    <td width="50%"><img src="docs/images/de/investigate.png" alt="KI-Befunde mit Ursache, Belegen und Optionen"><br><sub><b>KI-Tiefenanalyse</b> — jeder Befund mit Ursache, Belegen, Nachwachsen und Optionen.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/images/de/confirm.png" alt="Bestätigungsdialog mit den genauen Befehlen und Elementen"><br><sub><b>Bestätigen</b> — die genauen Elemente und Befehle, Warnungen und erforderliche Administratorrechte.</sub></td>
    <td width="50%"><img src="docs/images/de/summary.png" alt="Zusammenfassung der Bereinigung mit gemessenem freiem Speicherplatz und Vorbeugungsschritten"><br><sub><b>Zusammenfassung</b> — gemessener freier Speicherplatz, was noch in der Quarantäne liegt, und Vorbeugung per Klick.</sub></td>
  </tr>
</table>

## Erste Schritte

1. Laden Sie [Pare-0.4.1-win-x64.zip](https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip) herunter (oder holen Sie die eigenständige `pare-desktop.exe` und die SHA-256-Prüfsummen von der [Release-Seite](https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1)) und entpacken Sie die Datei an einen beliebigen Ort:

```powershell
Expand-Archive .\Pare-0.4.1-win-x64.zip -DestinationPath .\Pare
# SHA-256 mit den Prüfsummen der Release-Seite vergleichen, dann pare-desktop.exe als Administrator ausführen
Get-FileHash .\Pare-0.4.1-win-x64.zip -Algorithm SHA256
```

2. Klicken Sie mit der rechten Maustaste auf `pare-desktop.exe` und wählen Sie **Als Administrator ausführen**, um einen vollständigen Scan zu erhalten. Ohne erhöhte Rechte werden Ordner, die nur SYSTEM lesen kann, separat als nicht lesbar aufgelistet.
3. Wählen Sie unter **Windows 11 x64** ein Laufwerk, konfigurieren Sie beim ersten Aufruf der Bereinigungsphase einen KI-Anbieter, starten Sie eine Tiefenanalyse, prüfen Sie jeden Befund und bestätigen Sie.

Für skriptgesteuerte oder headless Workflows läuft der Kommandozeilenkern (`pare.exe`) direkt im Terminal:

```powershell
.\pare.exe scan --root 'D:\Workspace' --json '.\scan.json'
.\pare.exe plan --scan '.\scan.json' --json '.\plan.json'
```

## Konfiguration

- **KI-Anbieter und Protokolle.** Pare unterstützt drei Protokolle — **OpenAI Responses** (`openai-responses`), **Chat Completions** und **Anthropic Messages** — mit Voreinstellungen für DeepSeek (standardmäßig `deepseek-flash` über Responses), Qwen, Kimi, Zhipu und OpenAI. Lokale oder im LAN laufende Server mit **Ollama**, **LM Studio**, **vLLM** oder **llama.cpp** benötigen keinen API Key.
- **Speicherung der API-Schlüssel.** Schlüssel werden mit Windows DPAPI unter `%APPDATA%\Pare\advisor.json` verschlüsselt und können nur von Ihrem Windows-Konto entschlüsselt werden.
- **Untersuchungstiefe und Wiederholungen.** Wählen Sie pro Tiefenanalyse zwischen 60, 100 und 150 Schritten; ein Folgedurchlauf setzt die bisherige Abdeckung fort und summiert die Werte. Abbrechende Streams und `429`/`5xx`-Antworten werden automatisch mit Backoff wiederholt.
- **Sprache von Oberfläche und Bericht.** Wechseln Sie in den **Einstellungen** zwischen Englisch, Vereinfachtem Chinesisch, Traditionellem Chinesisch, Japanisch, Französisch und Deutsch; die KI verfasst ihre Befunde in der gewählten Sprache.
- **CLI-Optionen.** `pare plan` akzeptiert `--ttl` (Standard `24h`), und `pare apply` akzeptiert `--quarantine`, um das Standardverzeichnis `\.pare-quarantine` auf dem Zielvolume zu überschreiben.

**Benchmark-Hinweis.** Auf dem Entwicklungsrechner dauerte ein Durchlauf in Standardtiefe etwa zwei Minuten und verbrauchte 1,3 bis 1,5 Millionen Token. Mit dem Prompt-Caching von DeepSeek kosteten fünf Durchläufe insgesamt ¥0.73 (etwa ¥0.15 pro Durchlauf).

## So funktioniert es

```text
 Scan ──► AI deep dive ──► Confirm ──► Execute ──► Summary ──► Quarantine
 read-only   read-only tools   exact steps   quarantine first   measured     restore or
 index       + your consent    you approve   then templates     free space   purge later
```

| Phase | Was geschieht |
|---|---|
| **Scan** | Zählt das Laufwerk oder den Ordner parallel auf und erstellt einen Index aus Größen, Datei-IDs und Zeitstempeln. Reparsepunkte werden aufgelistet, aber nicht verfolgt. |
| **Tiefenanalyse** | Das Modell beginnt mit der Übersicht und lokal berechneten Hinweisen auf Auffälligkeiten (riesige Dateien, virtuelle Festplatten, Gruppen gleich großer Dateien, nebeneinander vorhandene Versionen, Binärdateien für mehrere Plattformen), grenzt dann mit seinen Werkzeugen ein und meldet Befunde, sobald die Belege ausreichen. Es gibt drei Tiefenstufen (60/100/150 Schritte); „Weiter“ übernimmt, was die vorige Runde bereits geprüft hat, sucht nur noch nicht gemeldete Probleme und summiert Schritte, Token und Dauer. |
| **Bestätigen** | Zeigt für jede gewählte Option die Dateien, die verschoben werden, oder die Befehle, die ausgeführt werden, samt Warnungen und dem Hinweis, ob Administratorrechte nötig sind. Befehle außerhalb der unterstützten Vorlagen müssen als gelesen angehakt werden. |
| **Ausführen** | Quarantänen laufen zuerst. Aktionsvorlagen sind auf eine Positivliste fester Vorlagen beschränkt, alle Benutzereingaben werden streng per regulärem Ausdruck oder Positivliste validiert (Vorlagen nehmen niemals frei eingegebene Shell-Befehle an); die meisten rufen Programme direkt auf, nur einzelne führen kontrollierte Unterbefehle aus (etwa `sh -c`, um die journald-Konfiguration zu schreiben, oder `cmd.exe /d /c`, um die Caches der Paketmanager zu leeren). |
| **Zusammenfassung** | Freier Speicherplatz vor und nach der Bereinigung, Bytes in Quarantäne mit Löschen-Schaltfläche, Ergebnisse je Option und Vorbeugungsschritte. |
| **Quarantäne** | Jeder Stapel auf lokalen Laufwerken, wiederherstellbar, ohne etwas zu überschreiben, das inzwischen den ursprünglichen Pfad belegt. Ein schlichter Verlauf früherer Bereinigungen steht am Ende. |

**Unterstützte Aktionsvorlagen:** eine WSL-Distribution auf ein anderes Laufwerk verschieben, ihre Festplatte sparse machen, journald verkleinern oder begrenzen und apt innerhalb von WSL bereinigen, npm- und pip-Caches bereinigen, `docker system prune`, DISM-Komponentenbereinigung, ein einzelnes Treiberpaket löschen, den Ruhezustand ausschalten.

## Datenschutz und Sicherheit

- **Was Ihren Rechner verlässt.** Verzeichnisstruktur, Dateinamen und der Inhalt der Dateien, die das Modell zum Lesen auswählt, werden an den von Ihnen konfigurierten Anbieter gesendet. Das Lesen von Dateien, die Zugangsdaten ähneln (SSH-Schlüssel, `.env`, Browser-Anmeldedaten, Zertifikate, Anmeldeinformationsspeicher), erfordert jedes Mal Ihre Zustimmung.
- **Was das Modell tun kann.** Seine Werkzeuge sind schreibgeschützt. Es schlägt vor; Pare validiert; Sie entscheiden. Text innerhalb gescannter Dateien wird als Daten behandelt, nie als Anweisung.
- **Wo Ihr Schlüssel liegt.** Der API-Schlüssel wird mit Windows DPAPI verschlüsselt unter `%APPDATA%\Pare\advisor.json` abgelegt und kann nur von Ihrem Windows-Konto entschlüsselt werden.
- **Was nie angetastet wird.** Das Stammverzeichnis des Volumes, `Windows` (außer den Ordnern für temporäre Dateien, Update-Downloads und Speicherabbilder), `System Volume Information`, der Papierkorb, `Recovery`, die Stammverzeichnisse von Profil und `AppData`, Auslagerungs- und Ruhezustandsdateien, `ProgramData\Microsoft` sowie `Program Files\WindowsApps` werden vom Ausführer selbst abgelehnt, was auch immer das Modell vorschlägt.

Siehe [docs/known-limitations.md](docs/known-limitations.md) für Grenzen der Scanabdeckung, Hinweise zum Modellkontext und Details zur Plattformkompatibilität sowie [SECURITY.md](SECURITY.md) für die Meldung von Schwachstellen und die Sicherheitsgarantien.

## Aus dem Quellcode bauen

```powershell
pnpm --dir desktop/frontend install
pnpm --dir desktop/frontend build
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pare-desktop.exe ./desktop
```

Die Wails-CLI wird nicht benötigt; Wails v2 wird als Go-Bibliothek verwendet. `pnpm --dir desktop/frontend dev` stellt die Oberfläche mit integrierten Demodaten im Browser bereit, für die Arbeit am Layout. Das Symbol und die Versionsressourcen der ausführbaren Datei werden aus `desktop/winres` mit [go-winres](https://github.com/tc-hib/go-winres) erzeugt.

Der Kommandozeilenkern (`pare scan`, `plan`, `apply`, `undo`, `serve`) ist in [docs/cli.md](docs/cli.md) dokumentiert. Designnotizen und die gestufte Roadmap finden Sie in [docs/design.md](docs/design.md) und [docs/development-plan.md](docs/development-plan.md) (auf Chinesisch verfasst).

## Lizenz

Pare wird unter der [MIT-Lizenz](LICENSE) veröffentlicht. Die Lizenzen aller in die ausführbare Datei einkompilierten Komponenten sind in [desktop/THIRD_PARTY_LICENSES.txt](desktop/THIRD_PARTY_LICENSES.txt) zusammengestellt; der Hinweis zu den Abhängigkeiten des Kerns steht in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Weitere Projekte von DRAG0NM

- [Pare-DSH](https://github.com/DRAG0NM/Pare-DSH) — DeepSeek-Harness-Plugin, das Pares schreibgeschützte KI-Datenträgeruntersuchung und die genehmigungsgesteuerte, umkehrbare Quarantäne-Bereinigung in DSH einbindet.
- [Bridge-DSH](https://github.com/DRAG0NM/Bridge-DSH) — Visuelles Delegations-Kontrollpanel und MCP-Brücke mit festgepinntem TLS-Zertifikat für DeepSeek Harness (Web und Desktop).
- [Protean-DSH](https://github.com/DRAG0NM/Protean-DSH) — Schaltungsdesign als Daten: Schaltplan, Netlist und ERC-Engine in einem und damit ein nativer EDA-Workflow für DeepSeek-Harness-Agenten.
- [Matlab-DSH](https://github.com/DRAG0NM/Matlab-DSH) — MATLAB / GNU Octave lokal aus DeepSeek Harness ausführen oder eine angemeldete MATLAB-Online-Sitzung steuern.
- [astro-theme-interleaf](https://github.com/DRAG0NM/astro-theme-interleaf) — Mehrsprachiges Astro-Blogtheme für ruhiges Lesen, feine Typografie und eine zurückhaltende japanische Ästhetik.
- [heartwork](https://github.com/DRAG0NM/heartwork) — Local-first-Gesundheitscanvas im Vergleich zur eigenen Baseline, mit einem evidenzgesteuerten KI-Coach.
- [SiteMind](https://github.com/DRAG0NM/SiteMind) — Kognitiver Multi-Agent für Anlagen und Assets, der Handbücher, SOPs, Tarife und Arbeitsaufträge in nachvollziehbare Entscheidungen verwandelt.
