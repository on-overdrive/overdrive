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
    "contextProfiles": []
  }
}
```

| Contribution | Content |
| --- | --- |
| `themes` | Themes written inline, in the format above. |
| `themeFiles` | Theme files relative to the plugin folder. |
| `agentProviders` | Custom agents: `identifier`, `displayName`, `command`, optional `resumeCommand` (with `{session}`) and `resumeLastCommand`. `{contextFile}` is replaced by the path of the task context, and `{prompt}` by the prompt of a scheduled task; only agents whose `command` has `{prompt}` can be scheduled. |
| `contextProfiles` | Profiles: `identifier`, `name`, `description`, `instructions`, `files`. Their identifier is prefixed with the plugin identifier. |

Plugins are listed in Settings → Plugins, where they can be disabled. A plugin
with an invalid manifest is listed with its error and stays disabled.

See [examples/plugins/nordic-night](../examples/plugins/nordic-night) for a
complete plugin.
