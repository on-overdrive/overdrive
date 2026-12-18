import { effect, inject, Injectable } from '@angular/core';
import type { PluginSettingsChangedEvent } from '@backend/domain';
import { Permission, Service as PluginsService } from '@backend/features/plugins';
import { ToastStore, type Toast } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { ThemeStore } from '@core/theme/theme-store';
import { PanelsStore, type SidePanelTab } from '@core/workspace/panels-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { PLUGIN_AGENT_TABS } from './plugin-agent-tabs';
import {
  PLUGIN_PAGE_PREFIX,
  PLUGIN_PANEL_TAB_PREFIX,
  PluginInterfaceStore,
  type PluginFrameSource,
} from './plugin-interface-store';
import { readThemeTokens } from './theme-tokens';

/** Marks the messages plugin frames send. */
const PLUGIN_SOURCE = 'overdrive-plugin';
/** Marks the messages sent to plugin frames. */
const HOST_SOURCE = 'overdrive-host';
/** Frames have an opaque origin, which no target origin can name. */
const ANY_ORIGIN = '*';

/** A frame of a plugin attached to the host. */
interface AttachedFrame {
  window: Window;
  source: PluginFrameSource;
}

/** A message a plugin frame sends. */
interface PluginMessage {
  source: typeof PLUGIN_SOURCE;
  type: 'ready' | 'call';
  identifier?: number;
  method?: string;
  parameters?: Record<string, unknown>;
}

/** A method of the plugin API answered by the interface rather than the backend. */
interface LocalMethod {
  permission: Permission;
  run: (frame: AttachedFrame, parameters: Record<string, unknown>) => unknown;
}

/** Thrown when a plugin calls a method it may not use; the backend words it alike. */
class PluginCallFailure extends Error {
  constructor(
    message: string,
    readonly kind: string,
  ) {
    super(message);
  }
}

/**
 * Connects the sandboxed frames running plugin code to the application. A
 * frame reaches nothing but this host, through messages; the host knows which
 * plugin a message comes from by the window that sent it, checks that the
 * plugin may use what it asks, and answers. Methods touching the interface are
 * answered here; the others go to the backend, which checks the permissions
 * again and asks the user when a permission says so.
 */
@Injectable({ providedIn: 'root' })
export class PluginHost {
  private readonly interfaceStore = inject(PluginInterfaceStore);
  private readonly toasts = inject(ToastStore);
  private readonly panels = inject(PanelsStore);
  private readonly tasks = inject(TasksStore);
  private readonly theme = inject(ThemeStore);
  private readonly agents = inject(AgentsStore);
  private readonly agentTabs = inject(PLUGIN_AGENT_TABS);
  private readonly frames = new Set<AttachedFrame>();

  private readonly localMethods: Record<string, LocalMethod> = {
    'notifications.show': {
      permission: Permission.PermissionNotifications,
      run: (frame, parameters) => {
        const tone = parameters['tone'];
        this.toasts.show(
          `${frame.source.pluginName}: ${text(parameters['message'])}`,
          tone === 'success' || tone === 'error' ? (tone as Toast['tone']) : 'information',
        );
      },
    },
    'statusBar.set': {
      permission: Permission.PermissionStatusBar,
      run: (frame, parameters) =>
        this.interfaceStore.setStatusBarItem({
          pluginIdentifier: frame.source.pluginIdentifier,
          identifier: identifierOf(parameters),
          title: text(parameters['title']),
          tooltip: optionalText(parameters['tooltip']),
          icon: optionalText(parameters['icon']),
        }),
    },
    'statusBar.remove': {
      permission: Permission.PermissionStatusBar,
      run: (frame, parameters) =>
        this.interfaceStore.removeStatusBarItem(
          frame.source.pluginIdentifier,
          identifierOf(parameters),
        ),
    },
    'commands.register': {
      permission: Permission.PermissionCommands,
      run: (frame, parameters) =>
        this.interfaceStore.registerCommand({
          pluginIdentifier: frame.source.pluginIdentifier,
          identifier: identifierOf(parameters),
          title: text(parameters['title']),
          icon: optionalText(parameters['icon']),
          shortcut: optionalText(parameters['shortcut']),
        }),
    },
    'commands.unregister': {
      permission: Permission.PermissionCommands,
      run: (frame, parameters) =>
        this.interfaceStore.unregisterCommand(
          frame.source.pluginIdentifier,
          identifierOf(parameters),
        ),
    },
    'panels.open': {
      permission: Permission.PermissionPanels,
      run: (frame, parameters) => {
        const identifier = `${frame.source.pluginIdentifier}:${identifierOf(parameters)}`;
        const pageKey = `${PLUGIN_PAGE_PREFIX}${identifier}`;
        if (this.interfaceStore.pages().some((page) => page.key === pageKey)) {
          this.panels.openPluginPage(pageKey);
          return;
        }
        const key = `${PLUGIN_PANEL_TAB_PREFIX}${identifier}`;
        if (!this.interfaceStore.panels().some((panel) => panel.key === key)) {
          throw new PluginCallFailure('The plugin has no such panel.', 'notFound');
        }
        this.panels.showSidePanel(key as SidePanelTab);
      },
    },
    'tasks.selected': {
      permission: Permission.PermissionTasksRead,
      run: () => this.tasks.selectedTask() ?? null,
    },
  };

  constructor() {
    this.interfaceStore.connect((pluginIdentifier, name, payload) =>
      this.send(pluginIdentifier, name, payload),
    );
    window.addEventListener('message', (event) => void this.receive(event));
    onRuntimeEvent<PluginSettingsChangedEvent>('plugins:settings-changed', (event) =>
      this.send(event.pluginIdentifier, 'settings.changed', null),
    );
    onRuntimeEvent('task:status-changed', (payload) =>
      this.broadcast(Permission.PermissionTasksRead, 'task.statusChanged', payload),
    );
    effect(() => {
      const task = this.tasks.selectedTask();
      this.broadcast(Permission.PermissionTasksRead, 'task.selected', task ?? null);
    });
    effect(() => {
      this.theme.appearance();
      this.theme.customTheme();
      // The theme store applies the tokens in its own effect; read them after.
      setTimeout(() => this.broadcastTheme());
    });
  }

  /** Lets a frame talk to the host; returns the function that detaches it. */
  attach(element: HTMLIFrameElement, source: PluginFrameSource): () => void {
    const contentWindow = element.contentWindow;
    if (!contentWindow) {
      return () => undefined;
    }
    const frame: AttachedFrame = { window: contentWindow, source };
    this.frames.add(frame);
    return () => {
      this.frames.delete(frame);
      if (source.panelIdentifier === '') {
        this.interfaceStore.forgetDynamicActions(source.pluginIdentifier);
      }
    };
  }

  /** Sends an event to every frame of a plugin. */
  send(pluginIdentifier: string, name: string, payload: unknown): void {
    for (const frame of this.frames) {
      if (frame.source.pluginIdentifier === pluginIdentifier) {
        this.post(frame, { type: 'event', name, payload });
      }
    }
  }

  private broadcast(permission: Permission, name: string, payload: unknown): void {
    for (const frame of this.frames) {
      if (this.interfaceStore.allows(frame.source.pluginIdentifier, permission)) {
        this.post(frame, { type: 'event', name, payload });
      }
    }
  }

  private broadcastTheme(): void {
    for (const frame of this.frames) {
      this.post(frame, { type: 'event', name: 'theme', payload: this.themePayload() });
    }
  }

  private themePayload(): unknown {
    return { appearance: this.theme.appearance(), tokens: readThemeTokens() };
  }

  private async receive(event: MessageEvent): Promise<void> {
    const frame = [...this.frames].find((candidate) => candidate.window === event.source);
    const message = event.data as PluginMessage | undefined;
    if (!frame || message?.source !== PLUGIN_SOURCE) {
      return;
    }
    if (message.type === 'ready') {
      const context = {
        pluginIdentifier: frame.source.pluginIdentifier,
        panelIdentifier: frame.source.panelIdentifier,
      };
      this.post(frame, { type: 'event', name: 'theme', payload: this.themePayload() });
      this.post(frame, { type: 'event', name: 'ready', payload: { context } });
      return;
    }
    if (message.type !== 'call' || typeof message.identifier !== 'number') {
      return;
    }
    try {
      const result = await this.call(frame, text(message.method), message.parameters ?? {});
      this.post(frame, { type: 'result', identifier: message.identifier, result });
    } catch (error) {
      const failure =
        error instanceof PluginCallFailure
          ? { kind: error.kind, message: error.message }
          : readFailure(error);
      this.post(frame, {
        type: 'result',
        identifier: message.identifier,
        error: { kind: failure.kind, message: failure.message },
      });
    }
  }

  private async call(
    frame: AttachedFrame,
    method: string,
    parameters: Record<string, unknown>,
  ): Promise<unknown> {
    const local = this.localMethods[method];
    if (local) {
      if (!this.interfaceStore.allows(frame.source.pluginIdentifier, local.permission)) {
        throw new PluginCallFailure(
          `${frame.source.pluginName} may not use ${local.permission}.`,
          'denied',
        );
      }
      return local.run(frame, parameters) ?? null;
    }
    if (method === 'tasks.startAgent') {
      return this.startAgent(frame, parameters);
    }
    return this.callBackend(frame, method, parameters);
  }

  /**
   * Starts an agent in a new tab of a task, in its worktree: the tab is opened
   * here, the backend asks the user and starts the agent in its terminal.
   */
  private async startAgent(
    frame: AttachedFrame,
    parameters: Record<string, unknown>,
  ): Promise<unknown> {
    if (
      !this.interfaceStore.allows(frame.source.pluginIdentifier, Permission.PermissionTasksCreate)
    ) {
      throw new PluginCallFailure(
        `${frame.source.pluginName} may not use ${Permission.PermissionTasksCreate}.`,
        'denied',
      );
    }
    const task = this.tasks.tasks().find((candidate) => candidate.id === parameters['taskId']);
    if (!task) {
      throw new PluginCallFailure('There is no such task.', 'notFound');
    }
    const providerIdentifier =
      optionalText(parameters['providerIdentifier']) ??
      (task.providerIdentifier || this.agents.defaultProvider());
    const terminalId = await this.agentTabs.open(task.id, providerIdentifier);
    try {
      await this.callBackend(frame, 'tasks.startAgent', {
        taskId: task.id,
        terminalId,
        providerIdentifier,
        prompt: text(parameters['prompt']),
      });
    } catch (error) {
      this.agentTabs.close(task.id, terminalId);
      throw error;
    }
    await this.agentTabs.started(terminalId);
    return { taskId: task.id, terminalId };
  }

  private async callBackend(
    frame: AttachedFrame,
    method: string,
    parameters: Record<string, unknown>,
  ): Promise<unknown> {
    const result = await PluginsService.Call(
      frame.source.pluginIdentifier,
      method,
      JSON.stringify(parameters),
    );
    return result ? JSON.parse(result) : null;
  }

  private post(frame: AttachedFrame, message: Record<string, unknown>): void {
    // A JSON copy drops what the structured clone of postMessage refuses.
    const copy = JSON.parse(JSON.stringify({ ...message, source: HOST_SOURCE })) as unknown;
    frame.window.postMessage(copy, ANY_ORIGIN);
  }
}

function text(value: unknown): string {
  return typeof value === 'string' ? value : '';
}

function optionalText(value: unknown): string | undefined {
  return typeof value === 'string' && value !== '' ? value : undefined;
}

function identifierOf(parameters: Record<string, unknown>): string {
  const identifier = text(parameters['identifier']);
  if (identifier === '') {
    throw new PluginCallFailure('An identifier is needed.', 'invalidInput');
  }
  return identifier;
}
