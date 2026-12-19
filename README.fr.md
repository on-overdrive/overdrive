<h1 align="center">Overdrive 🚀</h1>

<p align="center">
  <a href="README.md">English</a> ·
  <strong>Français</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh.md">中文</a> ·
  <a href="README.ar.md">العربية</a>
</p>


<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue"></a>
  <a href="https://github.com/on-overdrive/overdrive/actions/workflows/continuous-integration.yml"><img alt="Continuous integration" src="https://github.com/on-overdrive/overdrive/actions/workflows/continuous-integration.yml/badge.svg?branch=main"></a>
  <img alt="macOS" src="https://img.shields.io/badge/macOS-supported-000000?logo=apple&logoColor=white">
  <img alt="Linux" src="https://img.shields.io/badge/Linux-supported-FCC624?logo=linux&logoColor=black">
  <img alt="Windows" src="https://img.shields.io/badge/Windows-supported-0078D4">
</p>

<p align="center">
  <a href="https://on-overdrive.github.io/#film"><img alt="La fenêtre d’Overdrive : les projets et leurs tâches, une conversation avec un agent, et la pull request avec ses vérifications" src="docs/assets/overdrive-4.png"></a>
</p>

<p align="center">
  <a href="https://on-overdrive.github.io/#film">Voir la visite de 45 secondes avec le son</a>
</p>

Un poste de pilotage de bureau, léger et local, pour les agents de code.

Lancez Claude Code, Codex, OpenCode, Pi, Kimi Code ou n’importe quel agent en ligne de commande
côte à côte, chacun dans son propre worktree git et son propre vrai terminal.
Relisez le diff, indexez et committez, donnez à chaque tâche un contexte dédié,
reprenez les sessions après un redémarrage et soyez prévenu quand un agent pose
une question ou termine.

- **Natif et léger** : Go + Wails, un seul binaire, sans Chromium embarqué.
- **Local d’abord** : ni compte, ni relais, ni télémétrie.
- **Intégration poussée des agents** : des hooks pour un statut fiable, une
  reprise exacte des sessions.
- **Contexte spécialisé** : des profils de contexte réutilisables, plus des
  notes, des fichiers épinglés et la description du ticket par tâche, transmis à
  chaque agent.
- **Thèmes et plugins** : thèmes JSON et plugins déclaratifs.

## Fonctionnalités

- **Worktrees** : chaque tâche a sa branche et son worktree, depuis la branche de
  base, n’importe quelle révision ou une branche existante. Les fichiers partagés
  comme `.env` sont copiés et un script de préparation s’exécute d’abord
  ([configuration](docs/configuration.md)).
- **Le terminal d’abord** : les agents affichent leur véritable interface dans un
  pseudo-terminal, dessiné avec xterm.js, avec des shells à côté et une
  disposition conservée par tâche.
- **Agents** : Claude Code, Codex, OpenCode, Pi et Kimi Code intégrés, plus tout agent en ligne
  de commande déclaré dans les réglages ou un plugin.
- **Relecture et commit** : le diff avec la branche de base, l’indexation et
  l’abandon par fichier ou par bloc, les commits et les pushs.
- **Suivi des pull requests** : sur GitHub, GitLab ou Gitea, Overdrive vérifie la
  pull request d’une tâche toutes les quelques minutes, la rebase sur sa base, et
  demande à l’agent de résoudre les conflits, de corriger les vérifications en
  échec et de répondre aux relectures.
- **Limites d’utilisation** : voyez quand vous atteindrez les limites de votre
  forfait Claude au rythme actuel.
- **Transfert entre agents** : confiez le travail d’une session à un autre agent,
  avec vos notes et la conversation précédente.
- **Reprise de session** : chaque tâche reprend la dernière conversation de son
  agent, même après un redémarrage.
- **Ligne de commande** : les agents créent des worktrees, démarrent des tâches,
  les planifient et modifient les hooks de worktree
  ([ligne de commande](docs/command-line.md)).
- **Notifications** : des notifications natives quand un agent pose une question,
  termine son tour ou échoue.
- **Clavier** : une palette de commandes (`Cmd+K`) et des raccourcis pour les
  tâches, les volets et les panneaux.
- **Thèmes et plugins** : thèmes clair, sombre, fournis et personnels, et plugins
  déclaratifs ([thèmes et plugins](docs/plugins.md)).

<p align="center">
  <img alt="Un agent, un shell en dessous, et le panneau de gestion de source avec les vérifications de la branche" src="docs/assets/overdrive-2.png">
</p>

<p align="center">
  <img alt="Le tableau des pull requests : à retravailler, en attente de relecture, approuvées et brouillons" src="docs/assets/overdrive-3.png">
</p>

## Installation

macOS et Linux :

```sh
curl -fsSL https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.sh | sh
```

Windows (PowerShell) :

```powershell
irm https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.ps1 | iex
```

Chaque [version](https://github.com/on-overdrive/overdrive/releases) fournit aussi
un installateur Windows, une image disque macOS et les archives qu’installent les
scripts. `install.sh --help` liste les options, comme `--version` et
`--uninstall` ; `install.ps1` accepte `-Version` et `-Uninstall`.

overdrive cherche des mises à jour toutes les quelques heures et montre ce
qu’apporte une nouvelle version. La mise à jour se télécharge en arrière-plan et
s’applique au redémarrage. Sous macOS, les terminaux, les agents et les scripts
continuent de tourner pendant celui-ci ; sur les autres plateformes, le
redémarrage peut attendre la fin des sessions d’agents et des scripts en cours. Linux nécessite GTK 4 et WebKitGTK 6.0, et toutes les plateformes git.

## Développement

Prérequis : Go 1.26, Node 24, la CLI Wails v3 (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`).

```sh
wails3 task dev    # lancer avec rechargement à chaud
wails3 task test   # tests Go et frontend
wails3 task build  # build de production dans bin/
```

Pour publier une version, décrivez-la sous `Unreleased` dans `CHANGELOG.md`, puis
lancez `wails3 task release VERSION=x.y.z` : le tag construit les installateurs et
les archives et publie la version, avec cette section comme notes.

Les versions de développement viennent de la branche `develop` : lancez-y
`wails3 task release VERSION=x.y.z-dev`. Le tag publie une préversion, proposée
seulement à ceux qui ont choisi le canal Dev dans les paramètres, et les
changements restent sous `Unreleased` pour la version stable.

Lisez [docs/conventions.md](docs/conventions.md) avant de contribuer.

## Licence

MIT
