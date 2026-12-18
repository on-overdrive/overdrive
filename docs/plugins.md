# Themes and plugins

## Themes

A theme is a JSON file in the themes folder of the application
(`~/Library/Application Support/overdrive/themes` on macOS,
`%AppData%\overdrive\themes` on Windows, `~/.config/overdrive/themes` on
Linux). Reload the themes in Settings → Appearance after adding one.

```json
{
  "identifier": "paper",
  "name": "Paper",
  "appearance": "light",
  "tokens": { "--color-accent": "#b4542b", "--color-background": "#f7f2e8" },
  "terminal": { "background": "#fbf7ef", "foreground": "#3b352b" }
}
```

- `tokens` override the CSS custom properties declared in
  `frontend/src/styles.css`. Only names starting with `--` are accepted, and
  values cannot contain `;`, `{` or `}`.
- `terminal` uses the keys of the xterm.js theme: `background`, `foreground`,
  `cursor`, `selectionBackground` and the sixteen ANSI colors.
- Anything a theme leaves out keeps the built-in light or dark value of its
  `appearance`.

## Plugins

A plugin is a folder in the plugins folder holding a `plugin.json`
manifest. With `apiVersion` `1` a plugin is declarative. With `apiVersion` `2`
it can also run code — a background script and panels — in a sandbox, and
change the interface from that code. Either way, a plugin only does what you
allowed: see [Permissions](#permissions).

```json
{
  "apiVersion": 1,
  "identifier": "nordic-night",
  "name": "Nordic night",
  "version": "1.0.0",
  "description": "A theme, an agent and a profile.",
  "contributes": {
    "themes": [],
    "themeFiles": ["themes/nordic-night.json"],
    "agentProviders": [],
    "contextProfiles": [],
    "stylesheets": ["styles/frost.css"],
    "statusBarItems": [],
    "commands": []
  }
}
```

| Contribution      | Content                                                                                                                                                                                                                                                                                                          |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `themes`          | Themes written inline, in the format above.                                                                                                                                                                                                                                                                      |
| `themeFiles`      | Theme files relative to the plugin folder.                                                                                                                                                                                                                                                                       |
| `agentProviders`  | Custom agents: `identifier`, `displayName`, `command`, optional `resumeCommand` (with `{session}`) and `resumeLastCommand`. `{contextFile}` is replaced by the path of the task context, and `{prompt}` by the prompt of a scheduled task; only agents whose `command` has `{prompt}` can be scheduled.          |
| `contextProfiles` | Profiles: `identifier`, `name`, `description`, `instructions`, `files`. Their identifier is prefixed with the plugin identifier.                                                                                                                                                                                 |
| `stylesheets`     | CSS files relative to the plugin folder, at most 512 KiB each, added after the styles of the application.                                                                                                                                                                                                        |
| `statusBarItems`  | Buttons in the status bar, as actions (below).                                                                                                                                                                                                                                                                   |
| `commands`        | Entries of the command palette, grouped under the plugin name, as actions (below).                                                                                                                                                                                                                               |
| `panels`          | Version 2. Pages shown as tabs of the side panel: `identifier`, `title`, optional `icon`, `entry`, an HTML file relative to the plugin folder, and `location`: `sidePanel` (the default), or `main` for a page covering the task area, opened from a button of the title bar. See [Running code](#running-code). |

### Changing the interface

Stylesheets can restyle any part of the window. Prefer the custom properties of
`frontend/src/styles.css` and the element names of the components, such as
`app-status-bar` or `app-sidebar`, which change less often than class names.
A stylesheet can load remote resources (`@import`, `url()`): install only
plugins you trust.

An action, in `statusBarItems` or `commands`, has:

| Key                   | Content                                                                                                                                  |
| --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| `identifier`, `title` | Required. The title is shown on the button or in the palette.                                                                            |
| `url`                 | An `http` or `https` page opened in the browser.                                                                                         |
| `command`             | The identifier of a command of the application, such as `settings.open`, `task.new` or `ports.open`, the ones the command palette lists. |
| `tooltip`             | Optional text shown on hover.                                                                                                            |
| `icon`                | Optional icon of the application, such as `external`, `github` or `settings`.                                                            |
| `shortcut`            | Optional default shortcut of a command, such as `Mod+Alt+N`. It needs `Mod` or `Control`, and cannot take a shortcut of the application. |

An action has either a `url` or a `command`, not both. In a version 2 plugin
with a `main` script, an action with neither is handled by the code of the
plugin (see `overdrive.commands.register`). A plugin command is registered as
`plugin.<plugin identifier>.<identifier>`; actions cannot run plugin commands.

### Permissions

Every plugin needs permissions: the ones its contributions imply, and the ones
its code uses, declared in `permissions`. A new plugin, or an update asking
for more, does nothing until you review it in Settings → Plugins: **Approve**
gives each undecided permission its default, and each permission can then be
set to **Allow**, **Ask each time** or **Deny**. A denied contribution is not
applied; a denied call fails with the kind `denied`.

| Permission            | Implied by        | Risk   | Lets the plugin                                                                        |
| --------------------- | ----------------- | ------ | -------------------------------------------------------------------------------------- |
| `themes`              | `themes`          | low    | add themes                                                                             |
| `agents`              | `agentProviders`  | high   | add agents, whose command line runs when a task starts                                 |
| `contextProfiles`     | `contextProfiles` | medium | add context profiles                                                                   |
| `interface.styles`    | `stylesheets`     | medium | restyle the window                                                                     |
| `interface.statusBar` | `statusBarItems`  | low    | add status bar items                                                                   |
| `interface.commands`  | `commands`        | low    | add commands to the palette                                                            |
| `interface.panels`    | `panels`          | low    | show its panels                                                                        |
| `background`          | `main`            | low    | run its main script                                                                    |
| `notifications`       |                   | low    | show messages at the bottom of the window                                              |
| `projects.read`       |                   | medium | read the projects                                                                      |
| `tasks.read`          |                   | medium | read the tasks and follow their state                                                  |
| `issues.read`         |                   | medium | read the issues of Jira, with their parent                                             |
| `tasks.create`        |                   | high   | create tasks, or start agents in tasks, on a prompt                                    |
| `process.run`         |                   | high   | run programs on the computer with your rights                                          |
| `network:<origin>`    |                   | high   | send requests to one origin, such as `network:https://api.github.com`                  |
| `session:<origin>`    |                   | high   | sign in to a web application in a window of Overdrive, then send requests there as you |

The last three are checked at each call and default to **Ask each time**: the
plugin waits while a prompt shows what it wants to do — the exact command
line, the prompt of the task, the address — and you deny it, allow it once,
or always allow it. The others default to **Allow** once approved. Plugins
installed before permissions existed keep what they had.

### Running code

A version 2 plugin names a background script in `main` and pages in
`panels`. Both run in sandboxed frames: they get an opaque origin, so they
cannot reach the window, its storage or the bindings of the application, and
their content security policy lets them load only files of the application —
no request leaves the frame. Everything goes through `window.overdrive`, which
the application answers after checking the permissions of the plugin.

The background script gets `window.overdrive` already. A panel loads it:

```html
<script src="/plugin-sdk/overdrive.js"></script>
```

Plugin files are served at `/plugin-files/<identifier>/<path>`, so a panel
refers to its own files with relative paths. Hidden files and links leading
out of the plugin are not served. Use classic scripts, not modules. Panels
receive the theme of the application as custom properties, such as
`var(--color-text)` or `var(--font-sans)`.

| Call                                                                                           | Permission                  | Result                                                                                         |
| ---------------------------------------------------------------------------------------------- | --------------------------- | ---------------------------------------------------------------------------------------------- |
| `overdrive.ready()`                                                                            |                             | `{ pluginIdentifier, panelIdentifier }` once connected                                         |
| `overdrive.on(event, handler)`                                                                 |                             | a function that stops listening                                                                |
| `overdrive.storage.get(key)`, `set(key, value)`, `delete(key)`, `keys()`                       |                             | values kept for the plugin, 1 MiB in all                                                       |
| `overdrive.statusBar.set(identifier, { title, tooltip, icon, onClick })`, `remove(identifier)` | `interface.statusBar`       |                                                                                                |
| `overdrive.commands.register(identifier, handler, { title, icon, shortcut })`                  | `interface.commands`        | without a title, handles a command of the manifest                                             |
| `overdrive.commands.unregister(identifier)`                                                    | `interface.commands`        |                                                                                                |
| `overdrive.panels.open(identifier)`                                                            | `interface.panels`          | shows a panel or a page of the plugin                                                          |
| `overdrive.notifications.show(message, { tone })`                                              | `notifications`             | `tone` is `information`, `success` or `error`                                                  |
| `overdrive.projects.list()`                                                                    | `projects.read`             | the projects                                                                                   |
| `overdrive.tasks.list()`, `selected()`                                                         | `tasks.read`                | the tasks, the task on screen                                                                  |
| `overdrive.issues.get(key)`                                                                    | `issues.read`               | `{ key, summary, type, status, url, parent: { key, summary, type } }`; `notFound` without Jira |
| `overdrive.tasks.create({ projectId, providerIdentifier, prompt, title })`                     | `tasks.create`              | the task, whose agent starts on the prompt; `title` is optional                                |
| `overdrive.tasks.startAgent({ taskId, prompt, providerIdentifier })`                           | `tasks.create`              | `{ taskId, terminalId }`: a new agent tab of the task, same worktree                           |
| `overdrive.process.run(command, arguments, { directory, input, timeoutSeconds })`              | `process.run`               | `{ exitCode, standardOutput, standardError, truncated, timedOut }`                             |
| `overdrive.network.fetch(url, { method, headers, body })`                                      | `network:<origin>`          | `{ status, headers, body }`; redirects stay on the origin                                      |
| `overdrive.settings.get()`                                                                     |                             | the value of each setting of the plugin; `settings.changed` tells it changed                   |
| `overdrive.sessions.connect(url, { readyUrl, captureHeaders })`                                | `session:<origin>`          | once the user signed in; the window shows only when the sign-in page needs them                |
| `overdrive.sessions.fetch(url, { method, headers, body })`                                     | `session:<origin>`          | `{ status, headers, body, signedOut }`, sent from the page with its cookies                    |
| `overdrive.sessions.status(url)`, `disconnect(url)`                                            | `session:<origin>` declared | `{ connected, supported }`; closes the window                                                  |

Calls return promises, rejected with an error whose `kind` is `denied`,
`notFound` or `invalidInput` when they fail. `process.run` runs the program
without a shell, in the home folder unless `directory` gives an absolute
path, for at most a minute unless `timeoutSeconds` (up to 600) says otherwise.

Settings are declared in `contributes.settings`, each with an `identifier`, a
`title`, an optional `description`, a `type` (`text`, `number`, `boolean` or
`choice` with `choices: [{ value, title }]`) and an optional `default`. The
user changes them in Settings → Plugins.

A session keeps the cookies of a web application, such as one behind a
single sign-on page, in a window of Overdrive: they never reach the plugin.
`connect` opens it hidden and shows it when the user has to sign in; the user
is signed in once the window reaches `readyUrl`. The request headers named in
`captureHeaders`, such as a CSRF token the application's own page sends, are
added to the requests of `fetch`. `signedOut` tells that the session ended:
connect again. Sessions are available on Windows for now.

Events: `task.statusChanged` and `task.selected` (with `tasks.read`),
`command` and `statusBar.clicked` (with `{ identifier }`), and `theme`.
What the background script adds to the status bar and the palette goes away
when it stops.

See [examples/plugins/task-pulse](../examples/plugins/task-pulse) for a plugin
running code.

### Installing from a git repository

In Settings → Plugins, enter the address of a git repository, and optionally a
branch or tag, then press Install. overdrive clones the repository with the
installed `git`, so your credential helpers and SSH keys apply, checks that it
holds a valid `plugin.json` at its root, and moves it into the plugins folder
in a folder named after the plugin identifier. The identifier may then only
hold letters, digits, dots, dashes and underscores.

A plugin installed from a repository shows where it comes from and can be
updated, which runs `git pull --ff-only` in its folder. Any plugin can be
uninstalled, which deletes its folder.

A plugin shows as **Verified** when overdrive installed or updated it from a
repository of [github.com/on-overdrive](https://github.com/on-overdrive) and its
files are still the ones of that repository. One installed before this mark
existed gets it at its next update. The mark changes no permission: a verified
plugin asks for them as any other.

Plugins are listed in Settings → Plugins, where they can be disabled and
their permissions changed. A plugin with an invalid manifest is listed with its
error and stays disabled.

See [examples/plugins/nordic-night](../examples/plugins/nordic-night) for a
complete plugin.
