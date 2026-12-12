<p align="center">
  <img src="docs/images/fr/banner.svg" alt="Pare — Un enquêteur IA pour les disques Windows" width="100%">
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <b>Français</b> · <a href="README.de.md">Deutsch</a>
</p>

<p align="center">
  <img alt="Plateforme" src="https://img.shields.io/badge/platform-Windows%2011-0c0c0c?style=flat-square&labelColor=1b1b1b">
  <img alt="Version" src="https://img.shields.io/badge/version-0.4.1--preview-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="Licence" src="https://img.shields.io/badge/license-MIT-3a3a3a?style=flat-square&labelColor=1b1b1b">
  <img alt="Go" src="https://img.shields.io/badge/Go-core-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=go&logoColor=white">
  <img alt="Svelte" src="https://img.shields.io/badge/Svelte-UI-0c0c0c?style=flat-square&labelColor=1b1b1b&logo=svelte&logoColor=white">
</p>

<p align="center">
  <a href="https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip"><img alt="Télécharger pour Windows" src="https://img.shields.io/badge/T%C3%A9l%C3%A9charger%20pour%20Windows-v0.4.1%20pr%C3%A9version-d71920?style=for-the-badge&labelColor=0c0c0c&logo=windows&logoColor=white"></a>
</p>
<p align="center"><sub>Archive zip portable · 9.5 MB · sans installateur · <a href="https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1">notes de version et sommes de contrôle</a></sub></p>

# Pare

Les logiciels de nettoyage du commerce vident les caches que tout le monde possède. L'espace qui disparaît réellement est le plus souvent propre à une seule machine : un programme de mise à jour qui télécharge sans fin le même installateur de 300 Mo, un disque WSL qui grossit sans jamais rétrécir, un paramètre écrit dans la mauvaise section et ignoré en silence, des binaires natifs pour des plateformes que ce PC n'exécutera jamais. Pare est un enquêteur IA pour les disques Windows : il lit votre analyse, recoupe les programmes installés et l'état du système, et vous laisse confirmer chaque élément ou commande avant de déplacer quoi que ce soit vers une quarantaine réversible.

<p align="center">
  <img src="docs/images/fr/demo.gif" alt="Analyse, enquête de l'IA, confirmation et récapitulatif du nettoyage" width="100%">
</p>
<p align="center"><sub>Écrans enregistrés depuis le mode démo intégré ; les données sont fictives.</sub></p>

## Points forts

- **Il enquête au lieu d'appliquer des règles.** Le modèle travaille avec des outils en lecture seule : l'index de l'analyse, les en-têtes et le texte des fichiers, les programmes installés, les processus en cours et un ensemble fixe de diagnostics (WSL, magasin de pilotes, magasin de composants, clichés instantanés, Docker, hibernation). Chaque constat s'accompagne de ses preuves.
- **Tous les fournisseurs, y compris votre machine.** Trois protocoles — OpenAI Responses, Chat Completions et Anthropic Messages — avec des préréglages pour DeepSeek, Qwen, Kimi, Zhipu et OpenAI, plus Ollama, LM Studio, vLLM et llama.cpp en local ou sur le réseau local, sans clé d'API.
- **Causes profondes et prévention.** Chaque constat indique si le gaspillage reviendra. Si c'est le cas, Pare propose une étape de prévention, comme plafonner journald dans WSL, que vous pouvez lancer en un clic après le nettoyage.
- **Réversible par défaut.** Les fichiers et dossiers sont déplacés dans une quarantaine située sur le même volume et peuvent être restaurés lot par lot. La suppression définitive est une étape distincte et explicite.
- **Vérifié deux fois.** Les emplacements protégés, l'identité des fichiers, les modifications depuis l'analyse et les handles ouverts sont contrôlés à la construction du plan, puis de nouveau juste avant chaque déplacement.
- **Des chiffres honnêtes.** L'espace libre avant et après un nettoyage est mesuré, et non estimé ; l'espace encore occupé par la quarantaine est indiqué séparément.
- **Des analyses rapides et complètes.** Énumération parallèle des répertoires, avec le privilège de sauvegarde lorsque Pare est exécuté avec des droits élevés, afin que les dossiers réservés au système soient comptés au lieu d'être ignorés en silence.

## Un aperçu plus détaillé

<table>
  <tr>
    <td width="50%"><img src="docs/images/fr/overview.png" alt="Arborescence des répertoires liée à un treemap"><br><sub><b>Analyse</b> — arborescence et treemap ; les emplacements illisibles sont listés au lieu d'être comptés pour zéro.</sub></td>
    <td width="50%"><img src="docs/images/fr/investigate.png" alt="Constats de l'IA avec cause, preuves et options"><br><sub><b>Enquête de l'IA</b> — chaque constat avec sa cause, ses preuves, le risque de retour et les options.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/images/fr/confirm.png" alt="Boîte de dialogue de confirmation listant les commandes et éléments exacts"><br><sub><b>Confirmation</b> — les éléments et commandes exacts, les avertissements et les droits d'administrateur requis.</sub></td>
    <td width="50%"><img src="docs/images/fr/summary.png" alt="Récapitulatif du nettoyage avec espace libre mesuré et étapes de prévention"><br><sub><b>Récapitulatif</b> — espace libre mesuré, ce qui reste en quarantaine, et prévention en un clic.</sub></td>
  </tr>
</table>

## Pour commencer

1. Téléchargez [Pare-0.4.1-win-x64.zip](https://github.com/DRAG0NM/Pare/releases/download/v0.4.1/Pare-0.4.1-win-x64.zip) (ou récupérez le `pare-desktop.exe` autonome et les sommes de contrôle SHA-256 sur la [page de la version](https://github.com/DRAG0NM/Pare/releases/tag/v0.4.1)) et extrayez l'archive où vous voulez :

```powershell
Expand-Archive .\Pare-0.4.1-win-x64.zip -DestinationPath .\Pare
# Vérifiez le SHA-256 avec les sommes de contrôle de la version, puis lancez pare-desktop.exe en administrateur
Get-FileHash .\Pare-0.4.1-win-x64.zip -Algorithm SHA256
```

2. Faites un clic droit sur `pare-desktop.exe` et choisissez **Exécuter en tant qu'administrateur** pour une analyse complète. Sans élévation, les dossiers que seul SYSTEM peut lire sont listés séparément comme illisibles.
3. Choisissez un lecteur sous **Windows 11 x64**, configurez un fournisseur d'IA à la première entrée dans l'étape de nettoyage, lancez une enquête approfondie, examinez chaque constat et confirmez.

Pour les workflows scriptés ou sans interface, le cœur en ligne de commande (`pare.exe`) s'exécute directement dans le terminal :

```powershell
.\pare.exe scan --root 'D:\Workspace' --json '.\scan.json'
.\pare.exe plan --scan '.\scan.json' --json '.\plan.json'
```

## Configuration

- **Fournisseurs d'IA et protocoles.** Pare prend en charge trois protocoles — **OpenAI Responses** (`openai-responses`), **Chat Completions** et **Anthropic Messages** — avec des préréglages pour DeepSeek (par défaut `deepseek-flash` via Responses), Qwen, Kimi, Zhipu et OpenAI. Les serveurs locaux ou sur le réseau local qui font tourner **Ollama**, **LM Studio**, **vLLM** ou **llama.cpp** ne demandent aucune clé d'API.
- **Stockage des clés d'API.** Les clés sont chiffrées avec Windows DPAPI dans `%APPDATA%\Pare\advisor.json` et ne peuvent être déchiffrées que par votre compte Windows.
- **Profondeur d'enquête et nouvelles tentatives.** Choisissez entre 60, 100 et 150 étapes par enquête approfondie ; une exécution de suivi reprend la couverture précédente et cumule les totaux. Les flux interrompus et les réponses `429`/`5xx` sont retentés automatiquement avec un délai croissant.
- **Langue de l'interface et du rapport.** Passez de l'anglais au chinois simplifié, chinois traditionnel, japonais, français et allemand dans les **Paramètres** ; l'IA rédige ses constats dans la langue sélectionnée.
- **Options de la CLI.** `pare plan` accepte `--ttl` (par défaut `24h`), et `pare apply` accepte `--quarantine` pour remplacer le répertoire `\.pare-quarantine` par défaut sur le volume cible.

**Note de référence.** Sur la machine de développement, une exécution à profondeur standard a pris environ deux minutes et 1,3 à 1,5 million de jetons. Grâce au cache de prompts de DeepSeek, cinq exécutions ont coûté ¥0.73 au total (environ ¥0.15 chacune).

## Fonctionnement

```text
 Scan ──► AI deep dive ──► Confirm ──► Execute ──► Summary ──► Quarantine
 read-only   read-only tools   exact steps   quarantine first   measured     restore or
 index       + your consent    you approve   then templates     free space   purge later
```

| Étape | Ce qui se passe |
|---|---|
| **Analyse** | Énumère le lecteur ou le dossier en parallèle et construit un index des tailles, des identifiants de fichier et des horodatages. Les points d'analyse sont listés, mais pas suivis. |
| **Enquête approfondie** | Le modèle part de la vue d'ensemble et d'indices d'anomalies calculés localement (fichiers énormes, disques virtuels, grappes de fichiers de même taille, versions côte à côte, binaires multiplateformes), puis affine avec ses outils et signale ses constats dès que les preuves suffisent. Trois profondeurs sont proposées (60/100/150 étapes) ; « continuer » reprend ce que le tour précédent a déjà vérifié, ne cherche que les problèmes non encore signalés, et cumule étapes, jetons et durée. |
| **Confirmation** | Affiche, pour chaque option choisie, les fichiers qui seront déplacés ou les commandes qui seront exécutées, avec les avertissements et la nécessité éventuelle de droits d'administrateur. Les commandes extérieures aux modèles pris en charge doivent être cochées comme lues. |
| **Exécution** | Les mises en quarantaine passent en premier. Les modèles d'action sont limités à une liste blanche de modèles fixes, tous les paramètres saisis par l'utilisateur étant strictement validés par expression régulière ou liste blanche (les modèles n'acceptent jamais de commande shell libre) ; la plupart appellent directement les binaires, seuls certains exécutent des sous-commandes contrôlées (par exemple `sh -c` pour écrire la configuration de journald, ou `cmd.exe /d /c` pour vider les caches des gestionnaires de paquets). |
| **Récapitulatif** | Espace libre avant et après, octets en quarantaine avec un bouton de purge, résultats par option et étapes de prévention. |
| **Quarantaine** | Chaque lot sur les lecteurs locaux, restaurable sans écraser ce qui a pris depuis la place du chemin d'origine. Un historique simple des nettoyages passés figure en bas. |

**Modèles d'action pris en charge :** déplacer une distribution WSL vers un autre lecteur, rendre son disque creux (sparse), compacter ou plafonner journald et nettoyer apt dans WSL, nettoyer les caches npm et pip, `docker system prune`, nettoyage des composants avec DISM, supprimer un seul package de pilote, désactiver l'hibernation.

## Confidentialité et sécurité

- **Ce qui quitte votre machine.** La structure des répertoires, les noms de fichiers et le contenu des fichiers que le modèle choisit de lire sont envoyés au fournisseur que vous avez configuré. La lecture de fichiers de type identifiants (clés SSH, `.env`, données de connexion du navigateur, certificats, magasins d'identifiants) exige votre accord à chaque fois.
- **Ce que le modèle peut faire.** Ses outils sont en lecture seule. Il propose ; Pare valide ; vous décidez. Le texte contenu dans les fichiers analysés est traité comme des données, jamais comme des instructions.
- **Où se trouve votre clé.** La clé d'API est chiffrée avec Windows DPAPI dans `%APPDATA%\Pare\advisor.json` et ne peut être déchiffrée que par votre compte Windows.
- **Ce qui n'est jamais touché.** La racine du volume, `Windows` (sauf ses dossiers temporaires, de téléchargement des mises à jour et de vidage mémoire), `System Volume Information`, la corbeille, `Recovery`, les racines de profil et d'`AppData`, les fichiers de pagination et d'hibernation, `ProgramData\Microsoft` et `Program Files\WindowsApps` sont refusés par l'exécuteur lui-même, quoi que suggère le modèle.

Voir [docs/known-limitations.md](docs/known-limitations.md) pour les limites de couverture de l'analyse, les notes sur le contexte du modèle et la compatibilité des plateformes, et [SECURITY.md](SECURITY.md) pour le signalement des vulnérabilités et les garanties de sécurité.

## Compiler depuis les sources

```powershell
pnpm --dir desktop/frontend install
pnpm --dir desktop/frontend build
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pare-desktop.exe ./desktop
```

La CLI Wails n'est pas nécessaire ; Wails v2 est utilisé comme bibliothèque Go. `pnpm --dir desktop/frontend dev` sert l'interface dans un navigateur avec des données de démonstration intégrées, pour travailler sur la mise en page. L'icône et les ressources de version de l'exécutable sont générées à partir de `desktop/winres` avec [go-winres](https://github.com/tc-hib/go-winres).

Le cœur en ligne de commande (`pare scan`, `plan`, `apply`, `undo`, `serve`) est documenté dans [docs/cli.md](docs/cli.md). Les notes de conception et la feuille de route par étapes se trouvent dans [docs/design.md](docs/design.md) et [docs/development-plan.md](docs/development-plan.md) (rédigés en chinois).

## Licence

Pare est publié sous [licence MIT](LICENSE). Les licences de tout ce qui est compilé dans l'exécutable sont rassemblées dans [desktop/THIRD_PARTY_LICENSES.txt](desktop/THIRD_PARTY_LICENSES.txt) ; l'avis sur les dépendances du cœur se trouve dans [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Autres projets de DRAG0NM

- [Pare-DSH](https://github.com/DRAG0NM/Pare-DSH) — Plugin DeepSeek Harness qui intègre à DSH l'enquête disque IA en lecture seule de Pare et son nettoyage par quarantaine réversible soumis à approbation.
- [Bridge-DSH](https://github.com/DRAG0NM/Bridge-DSH) — Panneau de contrôle de délégation visuel et pont MCP à certificat TLS épinglé pour DeepSeek Harness (Web et bureau).
- [Protean-DSH](https://github.com/DRAG0NM/Protean-DSH) — La conception de circuits comme données : schéma, netlist et moteur ERC réunis pour offrir aux agents DeepSeek Harness un flux EDA natif.
- [Matlab-DSH](https://github.com/DRAG0NM/Matlab-DSH) — Exécuter MATLAB / GNU Octave en local depuis DeepSeek Harness, ou piloter une session MATLAB Online déjà connectée.
- [astro-theme-interleaf](https://github.com/DRAG0NM/astro-theme-interleaf) — Thème de blog Astro multilingue pensé pour une lecture calme, une typographie soignée et une esthétique japonaise discrète.
- [heartwork](https://github.com/DRAG0NM/heartwork) — Canevas de santé local-first mesuré à votre propre référence, avec un coach IA conditionné par les preuves.
- [SiteMind](https://github.com/DRAG0NM/SiteMind) — Multi-agent cognitif pour les actifs immobiliers qui transforme manuels, procédures, tarifs et bons de travail en décisions traçables.
