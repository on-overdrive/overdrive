import { computed, inject, Injectable, signal } from '@angular/core';
import {
  Service as PluginsService,
  type Action,
  type Permission,
  type UserInterface,
} from '@backend/features/plugins';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { isIconName, type IconName } from '@shared/icon/icon';
import { openExternalUrl } from '@core/runtime/external-link';

/** Prefix of the commands plugins add, which plugin actions cannot run. */
export const PLUGIN_COMMAND_PREFIX = 'plugin.';

/** Prefix of the side panel tabs showing a panel of a plugin. */
export const PLUGIN_PANEL_TAB_PREFIX = 'plugin:';

/** Prefix of the pages of plugins shown in the center of the window. */
export const PLUGIN_PAGE_PREFIX = 'plugin-page:';

/** The location of a panel shown in the center of the window. */
const MAIN_LOCATION = 'main';

/** The modifiers one of which a plugin shortcut needs. */
const PLUGIN_SHORTCUT_MODIFIERS: ReadonlySet<string> = new Set(['Mod', 'Control']);

/** Attribute marking the style elements a plugin added to the document. */
const PLUGIN_STYLE_ATTRIBUTE = 'data-plugin';

/** A status bar item a plugin added. */
export interface PluginStatusBarItem {
  key: string;
  title: string;
  tooltip: string;
  icon?: IconName;
  /** The command of the application it runs; empty for none. */
  command: string;
  run: () => void;
}

/** A frame running code of a plugin: its background script or a panel. */
export interface PluginFrameSource {
  key: string;
  pluginIdentifier: string;
  pluginName: string;
  /** Empty for the background script. */
  panelIdentifier: string;
  title: string;
  icon?: IconName;
  url: string;
}

/** A status bar item or a command the code of a plugin added while running. */
export interface DynamicAction {
  pluginIdentifier: string;
  identifier: string;
  title: string;
  tooltip?: string;
  icon?: string;
  shortcut?: string;
}

/** Sends an event to the frames of a plugin, given by the plugin host. */
export type PluginEventSender = (pluginIdentifier: string, name: string, payload: unknown) => void;

/**
 * Applies what the enabled plugins change in the interface: their stylesheets
 * after the application's own, their commands in the palette, their items in
 * the status bar, their panels and their background scripts, plus what their
 * code adds while it runs. Everything is reapplied when the plugins change.
 */
@Injectable({ providedIn: 'root' })
export class PluginInterfaceStore {
  private readonly commands = inject(CommandRegistry);
  readonly interfaces = signal<UserInterface[]>([]);
  private readonly dynamicStatusBarItems = signal<DynamicAction[]>([]);
  private readonly dynamicCommands = signal<DynamicAction[]>([]);
  private unregisterCommands: () => void = () => undefined;
  private sendEvent: PluginEventSender = () => undefined;

  readonly backgrounds = computed<PluginFrameSource[]>(() =>
    this.interfaces()
      .filter((plugin) => plugin.background)
      .map((plugin) => ({
        key: `${plugin.pluginIdentifier}:background`,
        pluginIdentifier: plugin.pluginIdentifier,
        pluginName: plugin.pluginName,
        panelIdentifier: '',
        title: plugin.pluginName,
        url: plugin.background,
      })),
  );

  readonly panels = computed<PluginFrameSource[]>(() => this.panelsAt(false));

  /** The panels shown in the center of the window, opened from the title bar. */
  readonly pages = computed<PluginFrameSource[]>(() => this.panelsAt(true));

  private panelsAt(main: boolean): PluginFrameSource[] {
    return this.interfaces().flatMap((plugin) =>
      (plugin.panels ?? [])
        .filter((panel) => (panel.location === MAIN_LOCATION) === main)
        .map((panel) => ({
          key: `${main ? PLUGIN_PAGE_PREFIX : PLUGIN_PANEL_TAB_PREFIX}${plugin.pluginIdentifier}:${panel.identifier}`,
          pluginIdentifier: plugin.pluginIdentifier,
          pluginName: plugin.pluginName,
          panelIdentifier: panel.identifier,
          title: panel.title,
          icon: isIconName(panel.icon) ? panel.icon : undefined,
          url: panel.url,
        })),
    );
  }

  readonly statusBarItems = computed<PluginStatusBarItem[]>(() => [
    ...this.interfaces().flatMap((plugin) =>
      (plugin.statusBarItems ?? []).map((action) => ({
        key: commandIdentifier(plugin.pluginIdentifier, action.identifier),
        title: action.title,
        tooltip: action.tooltip || action.title,
        icon: iconOf(action.icon),
        command: applicationCommandOf(action),
        run: () => this.run(plugin.pluginIdentifier, action),
      })),
    ),
    ...this.dynamicStatusBarItems().map((item) => ({
      key: `${commandIdentifier(item.pluginIdentifier, item.identifier)}:dynamic`,
      title: item.title,
      tooltip: item.tooltip || item.title,
      icon: iconOf(item.icon),
      command: '',
      run: () =>
        this.sendEvent(item.pluginIdentifier, 'statusBar.clicked', {
          identifier: item.identifier,
        }),
    })),
  ]);

  constructor() {
    void this.refresh();
    onRuntimeEvent('plugins:changed', () => void this.refresh());
  }

  /** Lets the plugin host deliver the events of the interface to plugin code. */
  connect(sender: PluginEventSender): void {
    this.sendEvent = sender;
  }

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    this.apply((await PluginsService.UserInterface()) ?? []);
  }

  /** Tells that a plugin may use a permission, allowed or asked each time. */
  allows(pluginIdentifier: string, permission: Permission): boolean {
    const plugin = this.interfaces().find(
      (candidate) => candidate.pluginIdentifier === pluginIdentifier,
    );
    return plugin?.permissions?.includes(permission) ?? false;
  }

  pluginName(pluginIdentifier: string): string {
    return (
      this.interfaces().find((plugin) => plugin.pluginIdentifier === pluginIdentifier)
        ?.pluginName ?? pluginIdentifier
    );
  }

  setStatusBarItem(item: DynamicAction): void {
    this.dynamicStatusBarItems.update((items) => [...withoutAction(items, item), item]);
  }

  removeStatusBarItem(pluginIdentifier: string, identifier: string): void {
    this.dynamicStatusBarItems.update((items) =>
      withoutAction(items, { pluginIdentifier, identifier }),
    );
  }

  registerCommand(command: DynamicAction): void {
    this.dynamicCommands.update((commands) => [...withoutAction(commands, command), command]);
    this.registerCommands();
  }

  unregisterCommand(pluginIdentifier: string, identifier: string): void {
    this.dynamicCommands.update((commands) =>
      withoutAction(commands, { pluginIdentifier, identifier }),
    );
    this.registerCommands();
  }

  /** Forgets what the code of a plugin added, when its frames stop. */
  forgetDynamicActions(pluginIdentifier: string): void {
    const kept = (actions: DynamicAction[]) =>
      actions.filter((action) => action.pluginIdentifier !== pluginIdentifier);
    this.dynamicStatusBarItems.update(kept);
    this.dynamicCommands.update(kept);
    this.registerCommands();
  }

  private apply(interfaces: UserInterface[]): void {
    applyStyles(interfaces);
    const active = new Set(interfaces.map((plugin) => plugin.pluginIdentifier));
    const kept = (actions: DynamicAction[]) =>
      actions.filter((action) => active.has(action.pluginIdentifier));
    this.dynamicStatusBarItems.update(kept);
    this.dynamicCommands.update(kept);
    this.interfaces.set(interfaces);
    this.registerCommands();
  }

  private registerCommands(): void {
    this.unregisterCommands();
    this.unregisterCommands = this.commands.register(
      ...this.interfaces().flatMap((plugin) =>
        (plugin.commands ?? []).map((action) => ({
          identifier: commandIdentifier(plugin.pluginIdentifier, action.identifier),
          title: action.title,
          group: plugin.pluginName,
          icon: iconOf(action.icon),
          shortcut: this.pluginShortcut(action.shortcut),
          run: () => this.run(plugin.pluginIdentifier, action),
        })),
      ),
      ...this.dynamicCommands().map((command) => ({
        identifier: commandIdentifier(command.pluginIdentifier, command.identifier),
        title: command.title,
        group: this.pluginName(command.pluginIdentifier),
        icon: iconOf(command.icon),
        shortcut: this.pluginShortcut(command.shortcut),
        run: () =>
          this.sendEvent(command.pluginIdentifier, 'command', { identifier: command.identifier }),
      })),
    );
  }

  /**
   * The shortcut a plugin asks for, when it cannot swallow typing: it needs
   * Mod or Control, so that a plugin cannot read the keys typed in a terminal
   * or the chat, and it cannot take a shortcut of the application.
   */
  private pluginShortcut(shortcut: string | undefined): string | undefined {
    if (!shortcut) {
      return undefined;
    }
    const parts = shortcut.split('+');
    if (parts.length < 2 || !parts.some((part) => PLUGIN_SHORTCUT_MODIFIERS.has(part))) {
      return undefined;
    }
    const taken = this.commands
      .commands()
      .some(
        (command) =>
          !command.identifier.startsWith(PLUGIN_COMMAND_PREFIX) &&
          command.shortcut?.toLowerCase() === shortcut.toLowerCase(),
      );
    return taken ? undefined : shortcut;
  }

  /**
   * Opens the page of an action, runs the application command it names, or
   * hands it to the code of the plugin.
   */
  private run(pluginIdentifier: string, action: Action): void {
    if (action.url) {
      void openExternalUrl(action.url);
    } else if (action.command) {
      this.commands.run(applicationCommandOf(action));
    } else {
      this.sendEvent(pluginIdentifier, 'command', { identifier: action.identifier });
    }
  }
}

function commandIdentifier(pluginIdentifier: string, identifier: string): string {
  return `${PLUGIN_COMMAND_PREFIX}${pluginIdentifier}.${identifier}`;
}

/** The application command an action runs: never the one of a plugin; empty for none. */
function applicationCommandOf(action: Action): string {
  const command = action.url ? '' : (action.command ?? '');
  return command.startsWith(PLUGIN_COMMAND_PREFIX) ? '' : command;
}

function iconOf(icon: string | undefined): IconName | undefined {
  return icon && isIconName(icon) ? icon : undefined;
}

function withoutAction(
  actions: DynamicAction[],
  removed: Pick<DynamicAction, 'pluginIdentifier' | 'identifier'>,
): DynamicAction[] {
  return actions.filter(
    (action) =>
      action.pluginIdentifier !== removed.pluginIdentifier ||
      action.identifier !== removed.identifier,
  );
}

/** Replaces the plugin style elements, appended last so that they win. */
function applyStyles(interfaces: UserInterface[]): void {
  for (const element of document.head.querySelectorAll(`style[${PLUGIN_STYLE_ATTRIBUTE}]`)) {
    element.remove();
  }
  for (const plugin of interfaces) {
    for (const style of plugin.styles ?? []) {
      const element = document.createElement('style');
      element.setAttribute(PLUGIN_STYLE_ATTRIBUTE, plugin.pluginIdentifier);
      element.textContent = style;
      document.head.append(element);
    }
  }
}
