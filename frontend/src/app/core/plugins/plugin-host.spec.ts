import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Permission, type UserInterface } from '@backend/features/plugins';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { AgentsStore } from '@core/workspace/agents-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { PLUGIN_AGENT_TABS, type PluginAgentTabs } from './plugin-agent-tabs';
import { PluginHost } from './plugin-host';
import { PluginInterfaceStore, type PluginFrameSource } from './plugin-interface-store';

const SOURCE: PluginFrameSource = {
  key: 'helper:background',
  pluginIdentifier: 'helper',
  pluginName: 'Helper',
  panelIdentifier: '',
  title: 'Helper',
  url: '/plugin-files/helper/@overdrive/background.html',
};

function pluginInterface(permissions: Permission[]): UserInterface {
  return {
    pluginIdentifier: 'helper',
    pluginName: 'Helper',
    styles: [],
    statusBarItems: [],
    commands: [],
    background: SOURCE.url,
    panels: [],
    permissions,
  };
}

/** Lets the host read a message and answer it. */
async function settle(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve));
}

describe('PluginHost', () => {
  let element: HTMLIFrameElement;
  let posted: Record<string, unknown>[];
  let agentTabs: { [Name in keyof PluginAgentTabs]: ReturnType<typeof vi.fn> };

  beforeEach(() => {
    TestBed.resetTestingModule();
    agentTabs = {
      open: vi.fn().mockResolvedValue('task:agent:new'),
      started: vi.fn().mockResolvedValue(undefined),
      close: vi.fn(),
    };
    // The real store loads the tasks from the backend.
    TestBed.configureTestingModule({
      providers: [
        {
          provide: TasksStore,
          useValue: {
            selectedTask: signal(undefined),
            tasks: signal([{ id: 'task', providerIdentifier: 'claude-code' }]),
          },
        },
        { provide: PLUGIN_AGENT_TABS, useValue: agentTabs },
        // The real store loads the agents from the backend.
        { provide: AgentsStore, useValue: { defaultProvider: () => 'claude-code' } },
      ],
    });
    // The real store loads the interface of the plugins from the backend.
    vi.spyOn(PluginInterfaceStore.prototype, 'refresh').mockResolvedValue();
    element = document.createElement('iframe');
    document.body.append(element);
    posted = [];
    vi.spyOn(element.contentWindow!, 'postMessage').mockImplementation((message: unknown) => {
      posted.push(message as Record<string, unknown>);
    });
  });

  afterEach(() => {
    element.remove();
    vi.restoreAllMocks();
  });

  function call(source: Window | null, method: string, parameters: Record<string, unknown>): void {
    window.dispatchEvent(
      new MessageEvent('message', {
        source,
        data: { source: 'overdrive-plugin', type: 'call', identifier: 1, method, parameters },
      }),
    );
  }

  function results(): Record<string, unknown>[] {
    return posted.filter((message) => message['type'] === 'result');
  }

  it('ignores the messages of windows it did not attach', async () => {
    TestBed.inject(PluginHost);
    call(element.contentWindow, 'statusBar.set', { identifier: 'count', title: '3' });
    await settle();
    expect(posted).toEqual([]);
  });

  it('refuses a method the plugin has no permission for', async () => {
    const host = TestBed.inject(PluginHost);
    const store = TestBed.inject(PluginInterfaceStore);
    store.interfaces.set([pluginInterface([Permission.PermissionNotifications])]);
    host.attach(element, SOURCE);

    call(element.contentWindow, 'statusBar.set', { identifier: 'count', title: '3' });
    await settle();
    expect(results()[0]['error']).toMatchObject({ kind: 'denied' });
    expect(store.statusBarItems()).toEqual([]);
  });

  it('adds a status bar item whose clicks reach the plugin', async () => {
    const host = TestBed.inject(PluginHost);
    const store = TestBed.inject(PluginInterfaceStore);
    store.interfaces.set([pluginInterface([Permission.PermissionStatusBar])]);
    host.attach(element, SOURCE);

    call(element.contentWindow, 'statusBar.set', { identifier: 'count', title: '3 tasks' });
    await settle();
    expect(results()[0]['error']).toBeUndefined();
    const [item] = store.statusBarItems();
    expect(item.title).toBe('3 tasks');

    item.run();
    expect(posted.at(-1)).toMatchObject({
      type: 'event',
      name: 'statusBar.clicked',
      payload: { identifier: 'count' },
    });
  });

  it('offers no way to run the commands of the application', async () => {
    const host = TestBed.inject(PluginHost);
    TestBed.inject(PluginInterfaceStore).interfaces.set([
      pluginInterface([Permission.PermissionCommands]),
    ]);
    const run = vi.spyOn(TestBed.inject(CommandRegistry), 'run');
    // Unknown here, the method goes to the backend, which has none either.
    vi.spyOn(globalThis, 'fetch').mockRejectedValue(new Error('no backend'));
    host.attach(element, SOURCE);

    call(element.contentWindow, 'commands.run', { identifier: 'project.run' });
    await settle();
    expect(run).not.toHaveBeenCalled();
  });

  it('keeps the shortcuts of plugins away from plain typing', async () => {
    const host = TestBed.inject(PluginHost);
    const store = TestBed.inject(PluginInterfaceStore);
    const registry = TestBed.inject(CommandRegistry);
    registry.register({
      identifier: 'palette.open',
      title: 'Palette',
      group: 'Application',
      shortcut: 'Mod+K',
      run: () => undefined,
    });
    store.interfaces.set([pluginInterface([Permission.PermissionCommands])]);
    host.attach(element, SOURCE);

    for (const [identifier, shortcut] of [
      ['letter', 'a'],
      ['option', 'Alt+a'],
      ['taken', 'Mod+K'],
      ['fine', 'Mod+Alt+P'],
    ]) {
      call(element.contentWindow, 'commands.register', { identifier, title: identifier, shortcut });
    }
    await settle();
    const shortcuts = Object.fromEntries(
      registry
        .commands()
        .filter((command) => command.identifier.startsWith('plugin.'))
        .map((command) => [command.title, command.shortcut]),
    );
    expect(shortcuts).toEqual({
      letter: undefined,
      option: undefined,
      taken: undefined,
      fine: 'Mod+Alt+P',
    });
  });

  it('forgets what the background script added once it stops', async () => {
    const host = TestBed.inject(PluginHost);
    const store = TestBed.inject(PluginInterfaceStore);
    store.interfaces.set([pluginInterface([Permission.PermissionStatusBar])]);
    const detach = host.attach(element, SOURCE);
    call(element.contentWindow, 'statusBar.set', { identifier: 'count', title: '3 tasks' });
    await settle();

    detach();
    expect(store.statusBarItems()).toEqual([]);
  });

  it('opens no agent tab for a plugin that may not start agents', async () => {
    const host = TestBed.inject(PluginHost);
    TestBed.inject(PluginInterfaceStore).interfaces.set([
      pluginInterface([Permission.PermissionTasksRead]),
    ]);
    host.attach(element, SOURCE);

    call(element.contentWindow, 'tasks.startAgent', { taskId: 'task', prompt: 'Update' });
    await settle();
    expect(results()[0]['error']).toMatchObject({ kind: 'denied' });
    expect(agentTabs.open).not.toHaveBeenCalled();
  });

  it('closes the agent tab when the agent does not start', async () => {
    const host = TestBed.inject(PluginHost);
    TestBed.inject(PluginInterfaceStore).interfaces.set([
      pluginInterface([Permission.PermissionTasksCreate]),
    ]);
    vi.spyOn(globalThis, 'fetch').mockRejectedValue(new Error('no backend'));
    host.attach(element, SOURCE);

    call(element.contentWindow, 'tasks.startAgent', { taskId: 'task', prompt: 'Update' });
    await settle();
    await settle();
    expect(agentTabs.open).toHaveBeenCalledWith('task', 'claude-code');
    expect(results()[0]['error']).toBeDefined();
    expect(agentTabs.close).toHaveBeenCalledWith('task', 'task:agent:new');
    expect(agentTabs.started).not.toHaveBeenCalled();
  });
});
