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
manifest. Plugins are declarative: they run no code. `apiVersion` is `1`.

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

| Contribution      | Content                                                                                                                                                                                                                                                                                                 |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `themes`          | Themes written inline, in the format above.                                                                                                                                                                                                                                                             |
| `themeFiles`      | Theme files relative to the plugin folder.                                                                                                                                                                                                                                                              |
| `agentProviders`  | Custom agents: `identifier`, `displayName`, `command`, optional `resumeCommand` (with `{session}`) and `resumeLastCommand`. `{contextFile}` is replaced by the path of the task context, and `{prompt}` by the prompt of a scheduled task; only agents whose `command` has `{prompt}` can be scheduled. |
| `contextProfiles` | Profiles: `identifier`, `name`, `description`, `instructions`, `files`. Their identifier is prefixed with the plugin identifier.                                                                                                                                                                        |
| `stylesheets`     | CSS files relative to the plugin folder, at most 512 KiB each, added after the styles of the application.                                                                                                                                                                                               |
| `statusBarItems`  | Buttons in the status bar, as actions (below).                                                                                                                                                                                                                                                          |
| `commands`        | Entries of the command palette, grouped under the plugin name, as actions (below).                                                                                                                                                                                                                      |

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
| `shortcut`            | Optional default shortcut of a command, such as `Mod+Alt+N`.                                                                             |

An action has either a `url` or a `command`, not both. A plugin command is
registered as `plugin.<plugin identifier>.<identifier>`; actions cannot run
plugin commands.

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

Plugins are listed in Settings → Plugins, where they can be disabled. A plugin
with an invalid manifest is listed with its error and stays disabled.

See [examples/plugins/nordic-night](../examples/plugins/nordic-night) for a
complete plugin.
