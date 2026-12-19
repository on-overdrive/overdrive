<h1 align="center">Overdrive 🚀</h1>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="README.fr.md">Français</a> ·
  <strong>Español</strong> ·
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
  <a href="https://on-overdrive.github.io/#film"><img alt="La ventana de Overdrive: los proyectos y sus tareas, una conversación con un agente y la pull request con sus comprobaciones" src="docs/assets/overdrive-4.png"></a>
</p>

<p align="center">
  <a href="https://on-overdrive.github.io/#film">Ver el recorrido de 45 segundos con sonido</a>
</p>

Un puesto de mando de escritorio, ligero y local, para agentes de programación.

Ejecuta Claude Code, Codex, OpenCode, Pi, Kimi Code o cualquier agente de línea de comandos en
paralelo, cada uno en su propio worktree de git y en su propio terminal real.
Revisa el diff, prepara y confirma los cambios, da a cada tarea un contexto
propio, reanuda las sesiones tras reiniciar y recibe un aviso cuando un agente
haga una pregunta o termine.

- **Nativo y ligero**: Go + Wails, un solo binario, sin Chromium incluido.
- **Local ante todo**: sin cuenta, sin intermediarios, sin telemetría.
- **Integración profunda con los agentes**: hooks para un estado fiable,
  reanudación exacta de las sesiones.
- **Contexto especializado**: perfiles de contexto reutilizables, más notas,
  archivos fijados y la descripción de la incidencia por tarea, entregados a cada
  agente.
- **Temas y plugins**: temas JSON y plugins declarativos.

## Funciones

- **Worktrees**: cada tarea tiene su rama y su worktree, desde la rama base,
  cualquier revisión o una rama existente. Los archivos compartidos como `.env`
  se copian y antes se ejecuta un script de preparación
  ([configuración](docs/configuration.md)).
- **El terminal primero**: los agentes muestran su interfaz real en un
  pseudoterminal, dibujado con xterm.js, con shells al lado y una disposición
  guardada por tarea.
- **Agentes**: Claude Code, Codex, OpenCode, Pi y Kimi Code incluidos, además de cualquier
  agente de línea de comandos declarado en los ajustes o en un plugin.
- **Revisar y confirmar**: el diff respecto a la rama base, preparar y descartar
  por archivo o por bloque, commits y pushes.
- **Seguimiento de pull requests**: en GitHub, GitLab o Gitea, Overdrive revisa la
  pull request de una tarea cada pocos minutos, hace rebase sobre su base y pide
  al agente que resuelva los conflictos, corrija las comprobaciones fallidas y
  responda a las revisiones.
- **Límites de uso**: mira cuándo alcanzarás los límites de tu plan de Claude al
  ritmo actual.
- **Transferencia entre agentes**: pasa el trabajo de una sesión a otro agente,
  con tus notas y la conversación anterior.
- **Reanudación de sesiones**: cada tarea reanuda la última conversación de su
  agente, incluso tras reiniciar.
- **Línea de comandos**: los agentes crean worktrees, inician tareas, las
  programan y cambian los hooks de worktree
  ([línea de comandos](docs/command-line.md)).
- **Notificaciones**: notificaciones nativas cuando un agente hace una pregunta,
  termina su turno o falla.
- **Teclado**: una paleta de comandos (`Cmd+K`) y atajos para tareas, divisiones
  y paneles.
- **Temas y plugins**: temas claro, oscuro, incluidos y propios, y plugins
  declarativos ([temas y plugins](docs/plugins.md)).

<p align="center">
  <img alt="Un agente, una shell debajo y el panel de control de código con las comprobaciones de la rama" src="docs/assets/overdrive-2.png">
</p>

<p align="center">
  <img alt="El tablero de pull requests: por rehacer, pendientes de revisión, aprobadas y borradores" src="docs/assets/overdrive-3.png">
</p>

## Instalación

macOS y Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.ps1 | iex
```

Cada [versión](https://github.com/on-overdrive/overdrive/releases) incluye además
un instalador de Windows, una imagen de disco de macOS y los archivos que instalan
los scripts. `install.sh --help` muestra las opciones, como `--version` y
`--uninstall`; `install.ps1` admite `-Version` y `-Uninstall`.

overdrive busca actualizaciones cada pocas horas y muestra lo que aporta una nueva
versión. La actualización se descarga en segundo plano y se aplica al reiniciar.
En macOS, los terminales, los agentes y los scripts siguen funcionando durante
el reinicio; en las demás plataformas, el reinicio puede esperar a que terminen
las sesiones de agentes y los scripts en marcha. Linux necesita GTK 4 y
WebKitGTK 6.0, y todas las plataformas necesitan git.

## Desarrollo

Requisitos: Go 1.26, Node 24, la CLI de Wails v3 (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`).

```sh
wails3 task dev    # ejecutar con recarga en caliente
wails3 task test   # pruebas de Go y del frontend
wails3 task build  # compilación de producción en bin/
```

Para publicar una versión, descríbela bajo `Unreleased` en `CHANGELOG.md` y
ejecuta `wails3 task release VERSION=x.y.z`: la etiqueta genera los instaladores y
los archivos y publica la versión, con esa sección como notas.

Las versiones de desarrollo salen de la rama `develop`: ejecuta allí
`wails3 task release VERSION=x.y.z-dev`. La etiqueta publica una versión
preliminar, ofrecida solo a quienes eligieron el canal Dev en los ajustes, y los
cambios siguen bajo `Unreleased` para la versión estable.

Consulta [docs/conventions.md](docs/conventions.md) antes de contribuir.

## Licencia

MIT
